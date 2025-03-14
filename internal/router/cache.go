package router

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// CachedResponse represents a cached HTTP response
type CachedResponse struct {
	Content     []byte
	ContentType string
	StatusCode  int
	Timestamp   time.Time
	Expires     time.Time
}

// CacheStorage is a simple in-memory cache
type CacheStorage struct {
	items map[string]CachedResponse
	mutex sync.RWMutex
	ttl   time.Duration
}

// NewCache creates a new cache with the given TTL (time to live)
func NewCache(ttl time.Duration) *CacheStorage {
	return &CacheStorage{
		items: make(map[string]CachedResponse),
		ttl:   ttl,
	}
}

// Get retrieves a cached response if it exists and is not expired
func (c *CacheStorage) Get(key string) (CachedResponse, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	response, exists := c.items[key]
	if !exists || time.Now().After(response.Expires) {
		// If expired, remove it
		if exists {
			delete(c.items, key)
		}
		return CachedResponse{}, false
	}

	return response, true
}

// Set adds a response to the cache
func (c *CacheStorage) Set(key string, response CachedResponse) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Set expiration time based on TTL
	response.Expires = time.Now().Add(c.ttl)
	c.items[key] = response
}

// Clear removes all items from the cache
func (c *CacheStorage) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.items = make(map[string]CachedResponse)
}

// ClearByPrefix removes items from the cache with keys starting with the given prefix
func (c *CacheStorage) ClearByPrefix(prefix string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for key := range c.items {
		if strings.HasPrefix(key, prefix) {
			delete(c.items, key)
		}
	}
}

// responseWriter is a custom ResponseWriter that captures the response
type responseWriter struct {
	http.ResponseWriter
	buffer    *bytes.Buffer
	status    int
	headerSet bool
}

// Write captures the response body
func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.headerSet {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.buffer.Write(b)
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.ResponseWriter.WriteHeader(code)
	rw.status = code
	rw.headerSet = true
}

// Header returns the response headers
func (rw *responseWriter) Header() http.Header {
	return rw.ResponseWriter.Header()
}

// generateCacheKey creates a unique key based on the request
func generateCacheKey(r *http.Request) string {
	// Base key on URL path
	key := r.URL.Path

	// Add query parameters
	if len(r.URL.RawQuery) > 0 {
		// Sort query parameters for consistent keys
		params := r.URL.Query()
		paramKeys := make([]string, 0, len(params))
		for k := range params {
			paramKeys = append(paramKeys, k)
		}
		sort.Strings(paramKeys)

		var queryParts []string
		for _, k := range paramKeys {
			values := params[k]
			sort.Strings(values) // Sort values for consistency
			for _, v := range values {
				queryParts = append(queryParts, k+"="+v)
			}
		}
		key += "?" + strings.Join(queryParts, "&")
	}

	// Generate a short hash for the key
	hasher := sha256.New()
	hasher.Write([]byte(key))
	return hex.EncodeToString(hasher.Sum(nil))[:16]
}

// CachingMiddleware creates a middleware that caches responses
func CachingMiddleware(cache *CacheStorage, routes []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only cache GET requests
			if r.Method != http.MethodGet {
				next.ServeHTTP(w, r)
				return
			}

			// Check if this route should be cached
			shouldCache := false
			for _, route := range routes {
				if strings.HasPrefix(r.URL.Path, route) {
					shouldCache = true
					break
				}
			}

			if !shouldCache {
				next.ServeHTTP(w, r)
				return
			}

			// Generate cache key
			key := generateCacheKey(r)

			// Check if response is cached
			if cachedResp, found := cache.Get(key); found {
				// Set caching headers
				w.Header().Set("Content-Type", cachedResp.ContentType)
				w.Header().Set("X-Cache", "HIT")
				w.Header().Set("Cache-Control", "public, max-age=60")
				w.Header().Set("ETag", fmt.Sprintf("\"%s\"", key))
				w.Header().Set("Last-Modified", cachedResp.Timestamp.Format(http.TimeFormat))

				// Check If-None-Match header for client-side caching
				if etag := r.Header.Get("If-None-Match"); etag != "" {
					if strings.Contains(etag, key) {
						w.WriteHeader(http.StatusNotModified)
						return
					}
				}

				// Check If-Modified-Since header
				if ifModStr := r.Header.Get("If-Modified-Since"); ifModStr != "" {
					if ifMod, err := time.Parse(http.TimeFormat, ifModStr); err == nil {
						if cachedResp.Timestamp.Before(ifMod.Add(time.Second)) {
							w.WriteHeader(http.StatusNotModified)
							return
						}
					}
				}

				w.WriteHeader(cachedResp.StatusCode)
				w.Write(cachedResp.Content)
				return
			}

			// Response not cached, capture it
			buf := &bytes.Buffer{}
			customWriter := &responseWriter{
				ResponseWriter: w,
				buffer:         buf,
				status:         http.StatusOK,
			}

			// Call the next handler
			next.ServeHTTP(customWriter, r)

			// Only cache successful responses
			if customWriter.status >= 200 && customWriter.status < 300 {
				contentType := customWriter.Header().Get("Content-Type")

				// Store in cache
				cache.Set(key, CachedResponse{
					Content:     buf.Bytes(),
					ContentType: contentType,
					StatusCode:  customWriter.status,
					Timestamp:   time.Now(),
				})

				// Set cache headers for the real response
				w.Header().Set("X-Cache", "MISS")
				w.Header().Set("Cache-Control", "public, max-age=60")
				w.Header().Set("ETag", fmt.Sprintf("\"%s\"", key))
				w.Header().Set("Last-Modified", time.Now().Format(http.TimeFormat))
			}

			// Write the real response - make sure headers are set before calling WriteHeader
			for k, v := range customWriter.Header() {
				for _, val := range v {
					w.Header().Add(k, val)
				}
			}

			// Only write the status code once
			if !customWriter.headerSet {
				w.WriteHeader(customWriter.status)
			} else {
				// If headers were already written, don't try to write them again
				// Just write the body directly
			}

			// Write the response body
			w.Write(buf.Bytes())
		})
	}
}

// Global cache instance
var pageCache *CacheStorage

// InitCache initializes the global page cache
func InitCache(ttl time.Duration) {
	pageCache = NewCache(ttl)
}

// GetCache returns the global page cache
func GetCache() *CacheStorage {
	if pageCache == nil {
		InitCache(5 * time.Minute) // Default TTL
	}
	return pageCache
}

// ClearCache clears the entire cache
func ClearCache() {
	if pageCache != nil {
		pageCache.Clear()
	}
}

// ClearCacheForCar clears cache entries related to a specific car
func ClearCacheForCar(carID int) {
	if pageCache != nil {
		carPath := fmt.Sprintf("/car/%d", carID)
		pageCache.ClearByPrefix(carPath)
	}
}

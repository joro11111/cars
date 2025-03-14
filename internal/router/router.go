package router

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
)

// Constants for API configuration
const (
	APIBaseURL = "http://localhost:3000/api" // Base URL for the API server
)

// Config is a configuration for the router
type Config struct {
	StaticDir string // Directory containing static files (CSS, JS, images)
}

// Router is a custom HTTP router that supports dynamic routes
type Router struct {
	staticHandler        http.Handler                      // Handler for static files
	staticDir            string                            // Directory for static files
	routes               map[string]http.Handler           // Simple routes (exact match)
	dynamicRoutes        map[string]string                 // Dynamic routes (pattern to capture names)
	dynamicRouteRegexps  map[string]*regexp.Regexp         // Regular expressions for dynamic routes
	dynamicRouteHandlers map[string]http.Handler           // Handlers for dynamic routes
	middleware           []func(http.Handler) http.Handler // Middleware stack
	notFoundHandler      http.Handler                      // Handler for 404 errors
	serverErrorHandler   http.Handler                      // Handler for 500 errors
	HandleStatic         func(http.Handler) http.Handler   // Middleware to process static files
}

// New creates a new router with the given configuration
func New(config Config, serverErrorHandler http.Handler) *Router {
	r := &Router{
		routes:               make(map[string]http.Handler),
		dynamicRoutes:        make(map[string]string),
		dynamicRouteRegexps:  make(map[string]*regexp.Regexp),
		dynamicRouteHandlers: make(map[string]http.Handler),
		middleware:           []func(http.Handler) http.Handler{},
		serverErrorHandler:   serverErrorHandler,
		staticDir:            config.StaticDir,
	}

	// Set up static file handling
	fileServer := http.FileServer(http.Dir(config.StaticDir))
	r.staticHandler = http.StripPrefix("/static/", fileServer)

	return r
}

// ServeHTTP implements the http.Handler interface
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Log the incoming request
	log.Printf("%s %s", req.Method, req.URL.Path)

	// Check if it's a static file request
	if strings.HasPrefix(req.URL.Path, "/static/") {
		// Try to get the image from the in-memory cache first if it's an image
		if isImageFileRequest(req.URL.Path) {
			// Extract the filename for cache lookup
			cacheKey := strings.TrimPrefix(req.URL.Path, "/")

			// Check if we have this image in the cache
			if imgData, found := imageCache.GetImage(cacheKey); found {
				// Serve the image from cache
				contentType := getContentTypeForImage(req.URL.Path)
				log.Printf("CACHE HIT: Serving %s from memory cache (%d bytes)", cacheKey, len(imgData))

				// Set cache headers
				w.Header().Set("Content-Type", contentType)
				w.Header().Set("Cache-Control", "public, max-age=86400") // Cache for 1 day
				w.Header().Set("Vary", "Accept-Encoding")
				w.Header().Set("X-Cache-Source", "memory-static")

				// Serve directly from memory
				w.Write(imgData)
				return
			} else {
				log.Printf("CACHE MISS: %s not found in cache", cacheKey)
			}
		}

		// If it's not an image or not in cache, use the standard static handler
		if r.HandleStatic != nil {
			r.HandleStatic(r.staticHandler).ServeHTTP(w, req)
		} else {
			r.staticHandler.ServeHTTP(w, req)
		}
		return
	}

	// Check if it's an API images request
	if strings.HasPrefix(req.URL.Path, "/api/images/") {
		if handler, exists := r.routes["/api/images/"]; exists {
			handler.ServeHTTP(w, req)
			return
		}
	}

	// Find the handler for the route
	handler := r.findHandler(req)

	// Apply middleware in reverse order (last added, first executed)
	for i := len(r.middleware) - 1; i >= 0; i-- {
		handler = r.middleware[i](handler)
	}

	// Execute the handler
	handler.ServeHTTP(w, req)
}

// findHandler returns the appropriate handler for the given request
func (r *Router) findHandler(req *http.Request) http.Handler {
	// Only handle GET requests for now
	if req.Method != http.MethodGet {
		return http.HandlerFunc(methodNotAllowedHandler)
	}

	// Check for exact route match
	if handler, ok := r.routes[req.URL.Path]; ok {
		return handler
	}

	// Check for dynamic route match
	for pattern, regexp := range r.dynamicRouteRegexps {
		log.Printf("Checking pattern %s against path %s", pattern, req.URL.Path)
		if regexp.MatchString(req.URL.Path) {
			log.Printf("Pattern %s matched path %s", pattern, req.URL.Path)
			// Extract parameters
			matches := regexp.FindStringSubmatch(req.URL.Path)
			log.Printf("Extracted matches: %v", matches)

			if len(matches) > 1 {
				// Create a new request with parameters
				paramNames := strings.Split(r.dynamicRoutes[pattern], ",")
				log.Printf("Parameter names: %v", paramNames)

				// Create a copy of the request to add parameters
				reqWithParams := req.Clone(req.Context())

				// Add parameters to request context and form values
				for i, paramName := range paramNames {
					if i+1 < len(matches) {
						paramValue := matches[i+1]
						log.Printf("Setting parameter %s = %s", paramName, paramValue)
						reqWithParams = WithParam(reqWithParams, paramName, paramValue)
					}
				}

				// Get the handler for this pattern
				routeHandler, exists := r.dynamicRouteHandlers[pattern]
				if !exists {
					return http.HandlerFunc(notFoundHandler)
				}

				// Return a handler function that will use the request with parameters
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					// Parse form values if needed
					req.ParseForm()

					// Copy parameters from context into form values for compatibility
					for i, paramName := range paramNames {
						if i+1 < len(matches) {
							req.Form.Set(paramName, matches[i+1])
							// Also copy parameters to the context of the current request
							req = WithParam(req, paramName, matches[i+1])
						}
					}

					// Set diagnostic headers
					req.Header.Set("X-Router-Param-Count", fmt.Sprintf("%d", len(paramNames)))
					req.Header.Set("X-Original-URL", req.URL.String())
					req.Header.Set("X-Router-Handler", pattern)

					// Call the actual handler with the updated request
					routeHandler.ServeHTTP(w, req)
				})
			}
		}
	}

	// If we got here, no route matched
	if r.notFoundHandler != nil {
		return r.notFoundHandler
	}

	return http.HandlerFunc(notFoundHandler)
}

// Get adds a GET route to the router
func (r *Router) Get(pattern string, handler http.Handler) {
	// Check if it's a dynamic route (contains {param})
	if strings.Contains(pattern, "{") && strings.Contains(pattern, "}") {
		r.addDynamicRoute("GET", pattern, handler)
	} else if strings.Contains(pattern, ":") {
		// Also support the :param format for dynamic routes
		r.addColonDynamicRoute("GET", pattern, handler)
	} else {
		r.routes[pattern] = handler
	}
}

// NotFound sets the handler for 404 errors
func (r *Router) NotFound(handler http.Handler) {
	r.notFoundHandler = handler
}

// Use adds middleware to the router
func (r *Router) Use(middleware func(http.Handler) http.Handler) {
	r.middleware = append(r.middleware, middleware)
}

// addDynamicRoute adds a dynamic route to the router
func (r *Router) addDynamicRoute(method, pattern string, handler http.Handler) {
	// Extract parameter names and build regex
	paramNames := []string{}
	regexPattern := "^"

	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			// Extract parameter name
			paramName := part[1 : len(part)-1]
			paramNames = append(paramNames, paramName)

			// Add capture group to regex
			regexPattern += "/([^/]+)"
		} else if part != "" {
			// Add literal part to regex
			regexPattern += "/" + part
		} else if i > 0 {
			// Add separator for empty parts, except at the beginning
			regexPattern += "/"
		}
	}

	// Add end of string anchor
	regexPattern += "$"

	// Add route to router
	r.dynamicRoutes[pattern] = strings.Join(paramNames, ",")
	r.dynamicRouteRegexps[pattern] = regexp.MustCompile(regexPattern)
	r.dynamicRouteHandlers[pattern] = handler
}

// addColonDynamicRoute adds a dynamic route with colon syntax to the router
func (r *Router) addColonDynamicRoute(method, pattern string, handler http.Handler) {
	// Extract parameter names and build regex
	paramNames := []string{}
	regexPattern := "^"

	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, ":") {
			// Extract parameter name
			paramName := part[1:]
			paramNames = append(paramNames, paramName)

			// Add capture group to regex
			regexPattern += "/([^/]+)"
		} else if part != "" {
			// Add literal part to regex
			regexPattern += "/" + part
		} else if i > 0 {
			// Add separator for empty parts, except at the beginning
			regexPattern += "/"
		}
	}

	// Add end of string anchor
	regexPattern += "$"

	// Add route to router
	r.dynamicRoutes[pattern] = strings.Join(paramNames, ",")
	r.dynamicRouteRegexps[pattern] = regexp.MustCompile(regexPattern)
	r.dynamicRouteHandlers[pattern] = handler

	log.Printf("Added dynamic route %s with regex %s and params %v", pattern, regexPattern, paramNames)
}

// methodNotAllowedHandler handles requests for methods that are not supported
func methodNotAllowedHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// notFoundHandler handles requests for routes that are not registered
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Page not found", http.StatusNotFound)
}

// RegisterHandlers registers all route handlers with the router
// This centralizes all route definitions in one place for easier maintenance
func RegisterHandlers(
	r *Router,
	homeHandler http.HandlerFunc,
	carDetailsHandler http.HandlerFunc,
	compareHandler http.HandlerFunc,
	comparisonHandler http.HandlerFunc,
	contactHandler http.HandlerFunc,
	notFoundHandler http.HandlerFunc,
) {
	// Set 404 handler
	r.notFoundHandler = notFoundHandler

	// Home page
	r.Get("/", homeHandler)

	// Set Cache-Control headers for static files
	r.HandleStatic = func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Add cache headers for static files
			w.Header().Set("Cache-Control", "public, max-age=86400") // Cache for 1 day

			// Add Vary header to ensure browser caches correctly
			w.Header().Set("Vary", "Accept-Encoding")

			next.ServeHTTP(w, r)
		})
	}

	// Add a proxy handler for API images
	apiImagesHandler := createAPIImagesProxyHandler()
	r.routes["/api/images/"] = http.StripPrefix("/api/images/", apiImagesHandler)

	// Add handlers for specific image files to ensure they're caught by the router
	r.Get("/api/images/lexus_rx.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/toyota_corolla.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/honda_civic.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/bmw_3series.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/audi_a4.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/mercedes_eclass.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/hyundai_sonata.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/ford_f150.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/chevrolet_silverado.jpg", http.StripPrefix("/api/images/", apiImagesHandler))
	r.Get("/api/images/nissan_altima.jpg", http.StripPrefix("/api/images/", apiImagesHandler))

	// Car details page - try both dynamic route formats to ensure it works
	r.Get("/car/:id", carDetailsHandler)

	// For debugging, also add a simple direct route for car with ID 1
	r.Get("/car/1", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Create a copy of the request with the ID parameter set
		newReq := r.Clone(r.Context())
		newReq = WithParam(newReq, "id", "1")

		// Call the real handler with the modified request
		carDetailsHandler(w, newReq)
	}))

	// Compare page
	r.Get("/compare", compareHandler)

	// Comparison page
	r.Get("/comparison", comparisonHandler)

	// Contact page
	r.Get("/contact", contactHandler)

	// Load common middleware
	r.Use(LoggingMiddleware)
	r.Use(SecurityHeadersMiddleware)
}

// createAPIImagesProxyHandler creates a proxy handler for API images
func createAPIImagesProxyHandler() http.Handler {
	// Use the file server as a fallback for images not in cache
	fileServer := http.FileServer(http.Dir("api/img"))

	// Initialize the image cache if it's not already initialized
	if imageCache == nil {
		InitImageCache()
	}

	// Add a wrapper to handle caching and logging
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract the filename for logging
		filename := r.URL.Path
		if strings.HasPrefix(filename, "/") {
			filename = filename[1:]
		}

		log.Printf("Serving image: %s", filename)

		// Add caching headers for images
		w.Header().Set("Cache-Control", "public, max-age=86400") // Cache for 1 day
		w.Header().Set("Vary", "Accept-Encoding")

		// Try to get the image from the in-memory cache first
		if imgData, found := imageCache.GetImage(filename); found {
			// If we have the image in the cache, serve it directly
			contentType := "image/jpeg"
			if strings.HasSuffix(filename, ".png") {
				contentType = "image/png"
			}

			// Set appropriate headers
			w.Header().Set("Content-Type", contentType)
			w.Header().Set("X-Cache-Source", "memory")

			// Serve from memory
			w.Write(imgData)
			return
		}

		// If the image is not in memory cache, use the file server
		fileServer.ServeHTTP(w, r)
	})
}

// LoggingMiddleware logs information about each request
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

// SecurityHeadersMiddleware adds security-related headers to responses
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Add security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		next.ServeHTTP(w, r)
	})
}

// isImageFileRequest checks if the request is for an image file
func isImageFileRequest(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif"
}

// getContentTypeForImage returns the appropriate content type for an image file
func getContentTypeForImage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	default:
		return "application/octet-stream"
	}
}

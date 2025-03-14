package router

import (
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ImageCache stores pre-loaded images in memory
type ImageCache struct {
	images     map[string][]byte
	mutex      sync.RWMutex
	lastLoaded time.Time
	sources    map[string]string // Track where each image was loaded from
}

// Global image cache instance
var imageCache *ImageCache

// InitImageCache initializes the image cache
func InitImageCache() {
	imageCache = &ImageCache{
		images:     make(map[string][]byte),
		lastLoaded: time.Now(),
		sources:    make(map[string]string),
	}

	// Preload all images in the background
	go PreloadAllImages()
}

// GetImageCache returns the global image cache
func GetImageCache() *ImageCache {
	if imageCache == nil {
		InitImageCache()
	}
	return imageCache
}

// GetImage retrieves an image from the cache
func (c *ImageCache) GetImage(filename string) ([]byte, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	data, exists := c.images[filename]
	return data, exists
}

// SetImage adds an image to the cache
func (c *ImageCache) SetImage(filename string, data []byte, source string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.images[filename] = data
	c.sources[filename] = source
}

// GetImageSource returns the source of a cached image
func (c *ImageCache) GetImageSource(filename string) string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.sources[filename]
}

// PreloadAllImages loads all images from various directories into memory
func PreloadAllImages() {
	if imageCache == nil {
		InitImageCache()
	}

	// Start preloading each type of image in parallel
	var wg sync.WaitGroup
	wg.Add(2)

	// Preload API images
	go func() {
		defer wg.Done()
		PreloadAPIImages()
	}()

	// Preload static background images
	go func() {
		defer wg.Done()
		PreloadStaticImages()
	}()

	// Wait for both preloading operations to complete
	wg.Wait()

	// Log completion
	log.Printf("Completed preloading all images. Total: %d images in cache.", len(imageCache.images))
}

// PreloadAPIImages loads all images from the API img directory into memory
func PreloadAPIImages() {
	// Directory containing car images
	imgDir := "api/img"

	// If relative path doesn't exist, try to get the absolute path
	if _, err := os.Stat(imgDir); os.IsNotExist(err) {
		// Try to get current working directory
		cwd, err := os.Getwd()
		if err == nil {
			imgDir = filepath.Join(cwd, "api", "img")
		}
	}

	// Ensure the directory exists
	if _, err := os.Stat(imgDir); os.IsNotExist(err) {
		log.Printf("Error: API Image directory not found at %s", imgDir)
		return
	}

	log.Printf("Preloading API images from %s", imgDir)
	startTime := time.Now()

	// List all files in the directory
	files, err := ioutil.ReadDir(imgDir)
	if err != nil {
		log.Printf("Error reading API image directory: %v", err)
		return
	}

	// Load each image file in parallel using goroutines
	var wg sync.WaitGroup

	for _, file := range files {
		// Skip directories and zone identifier files
		if file.IsDir() || strings.HasSuffix(file.Name(), ":Zone.Identifier") {
			continue
		}

		// Only process image files
		ext := filepath.Ext(file.Name())
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
			continue
		}

		wg.Add(1)
		go func(filename string) {
			defer wg.Done()

			// Read the file contents
			data, err := ioutil.ReadFile(filepath.Join(imgDir, filename))
			if err != nil {
				log.Printf("Error reading API image file %s: %v", filename, err)
				return
			}

			// Add to cache
			imageCache.SetImage(filename, data, "api")
			log.Printf("Cached API image: %s (%d bytes)", filename, len(data))
		}(file.Name())
	}

	// Wait for all goroutines to complete
	wg.Wait()

	// Log completion
	log.Printf("Preloaded %d API images in %v", len(files), time.Since(startTime))
}

// PreloadStaticImages loads background images from the static directory into memory
func PreloadStaticImages() {
	// Directory containing static images
	imgDir := "static"

	// If relative path doesn't exist, try to get the absolute path
	if _, err := os.Stat(imgDir); os.IsNotExist(err) {
		// Try to get current working directory
		cwd, err := os.Getwd()
		if err == nil {
			imgDir = filepath.Join(cwd, "static")
		}
	}

	// Ensure the directory exists
	if _, err := os.Stat(imgDir); os.IsNotExist(err) {
		log.Printf("Error: Static directory not found at %s", imgDir)
		return
	}

	log.Printf("Preloading static background images from %s", imgDir)
	startTime := time.Now()

	// List all files in the directory
	files, err := ioutil.ReadDir(imgDir)
	if err != nil {
		log.Printf("Error reading static directory: %v", err)
		return
	}

	// Load each image file in parallel using goroutines
	var wg sync.WaitGroup
	backgroundImgCount := 0

	for _, file := range files {
		// Skip directories, subdirectories, and zone identifier files
		if file.IsDir() || strings.HasSuffix(file.Name(), ":Zone.Identifier") {
			continue
		}

		// Only process image files
		ext := filepath.Ext(file.Name())
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
			continue
		}

		wg.Add(1)
		backgroundImgCount++

		go func(filename string) {
			defer wg.Done()

			// Read the file contents
			data, err := ioutil.ReadFile(filepath.Join(imgDir, filename))
			if err != nil {
				log.Printf("Error reading static image file %s: %v", filename, err)
				return
			}

			// For cache key, store as static/filename so it matches the URL path when requested
			cacheKey := "static/" + filename
			imageCache.SetImage(cacheKey, data, "static")
			log.Printf("Cached background image: %s (%d bytes)", filename, len(data))
		}(file.Name())
	}

	// Wait for all goroutines to complete
	wg.Wait()

	// Log completion
	log.Printf("Preloaded %d background images in %v", backgroundImgCount, time.Since(startTime))
}

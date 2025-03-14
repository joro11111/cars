package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/cars-showcase/internal/api"
	"github.com/cars-showcase/internal/handlers"
	"github.com/cars-showcase/internal/router"
	"github.com/cars-showcase/internal/templates"
)

// Constants for server configuration
const (
	DefaultServerPort       = "8080"           // Default port to run the server on
	MaxPortSearchAttempts   = 10               // Maximum number of attempts to find an available port
	GracefulShutdownTimeout = 30 * time.Second // Time to wait for connections to close during shutdown
	APICacheTTL             = 5 * time.Minute  // Time to live for API cache
	PageCacheTTL            = 2 * time.Minute  // Time to live for page cache
)

// findAvailablePort tries to find an available port starting from the given port
// It incrementally checks ports until it finds one that's available
// If no port is found after MaxPortSearchAttempts, it returns a random high port
func findAvailablePort(startPort string) string {
	portNum, err := strconv.Atoi(startPort)
	if err != nil {
		log.Printf("Invalid port %s, using default 8080", startPort)
		portNum = 8080
	}

	for attempts := 0; attempts < MaxPortSearchAttempts; attempts++ {
		port := strconv.Itoa(portNum + attempts)
		ln, err := net.Listen("tcp", ":"+port)
		if err == nil {
			ln.Close()
			return port
		}
		log.Printf("Port %s is in use, trying %s", port, strconv.Itoa(portNum+attempts+1))
	}

	// If we couldn't find a port after MaxPortSearchAttempts, return a random high port
	randomPort := 8000 + (portNum % 1000)
	log.Printf("Could not find available port after %d attempts, using %d", MaxPortSearchAttempts, randomPort)
	return strconv.Itoa(randomPort)
}

// findDirInPaths attempts to find a directory in multiple possible locations
// This is useful for finding template and static directories which may be in different
// locations depending on how the application is run (development or production)
func findDirInPaths(dirName string, paths []string) (string, error) {
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			log.Printf("Found %s at: %s", dirName, path)
			return path, nil
		}
	}
	return "", fmt.Errorf("could not find %s directory in any of the following paths: %v", dirName, paths)
}

// main is the entry point of the application
// It starts the API server if needed, sets up the web server with all necessary
// components, and listens for incoming HTTP requests
func main() {
	// Initialize the caching systems
	api.InitAPICache(APICacheTTL)
	router.InitCache(PageCacheTTL)
	router.InitImageCache() // Initialize the image cache for preloading API images

	// Initialize the analytics system
	api.InitAnalytics()
	defer api.ShutdownAnalytics()

	// Log startup analytics event
	api.LogAnalyticsEvent("system", "startup", map[string]string{
		"time": time.Now().Format(time.RFC3339),
		"pid":  strconv.Itoa(os.Getpid()),
	})

	// Create a channel to listen for OS signals for graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	apiCmd := startAPIServerIfNeeded()

	// Get current working directory for file path resolution
	rootDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting working directory: %v", err)
	}

	// Log the working directory for debugging
	log.Printf("Working directory: %s", rootDir)

	// Make sure we have the necessary directories
	apiImgDir := filepath.Join(rootDir, "api", "img")
	if _, err := os.Stat(apiImgDir); os.IsNotExist(err) {
		log.Printf("Warning: API images directory not found at %s", apiImgDir)
	} else {
		log.Printf("Found API images directory at: %s", apiImgDir)
	}

	// Find template directory by checking multiple possible locations
	templateDirs := []string{
		filepath.Join(rootDir, "templates"),
		filepath.Join(rootDir, "..", "templates"),
		filepath.Join(rootDir, "../..", "templates"),
	}

	templateDir, err := findDirInPaths("templates", templateDirs)
	if err != nil {
		log.Fatalf("%v", err)
	}

	// Load HTML templates from the template directory
	tmplManager := templates.NewManager(templateDir)
	if err := tmplManager.LoadTemplates(); err != nil {
		log.Fatalf("Error loading templates: %v", err)
	}

	// Find static directory for CSS, JS, and images
	staticDirs := []string{
		filepath.Join(rootDir, "static"),
		filepath.Join(rootDir, "..", "static"),
		filepath.Join(rootDir, "../..", "static"),
	}

	staticDir, err := findDirInPaths("static", staticDirs)
	if err != nil {
		log.Fatalf("%v", err)
	}

	// Initialize API client for communicating with the API server
	apiClient := api.NewClient()

	// Initialize all HTTP handlers with their dependencies
	homeHandler := handlers.NewHomeHandler(apiClient, tmplManager)
	carDetailsHandler := handlers.NewCarDetailsHandler(apiClient, tmplManager)
	compareHandler := handlers.NewCompareHandler(apiClient, tmplManager)
	comparisonHandler := handlers.NewComparisonHandler(apiClient, tmplManager)
	contactHandler := handlers.NewContactHandler(tmplManager)
	errorHandler := handlers.NewErrorHandler(tmplManager)

	// Setup router with custom 404 and 500 error handlers
	notFoundHandler := func(w http.ResponseWriter, r *http.Request) {
		errorHandler.Handle404(w, r)
	}

	serverErrorHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errorHandler.Handle500(w, r, nil)
	})

	// Create router with static file handling
	r := router.New(router.Config{
		StaticDir: staticDir,
	}, serverErrorHandler)

	// Register all route handlers
	router.RegisterHandlers(
		r,
		homeHandler.ServeHTTP,
		carDetailsHandler.ServeHTTP,
		compareHandler.ServeHTTP,
		comparisonHandler.ServeHTTP,
		contactHandler.ServeHTTP,
		notFoundHandler,
	)

	// Add test route for 500 error page
	r.Get("/test/500", errorHandler.HandleInternalServerError(fmt.Errorf("This is a test error")))

	// Add caching middleware for improved performance
	pageCache := router.GetCache()
	cachableRoutes := []string{
		"/",           // Home page
		"/car/",       // Car details pages
		"/compare",    // Compare page
		"/comparison", // Comparison page
		"/contact",    // Contact page
	}

	// Wrap the router with caching middleware
	cachingHandler := router.CachingMiddleware(pageCache, cachableRoutes)(r)

	// Find available port and start server
	port := findAvailablePort(DefaultServerPort)

	// Configure the HTTP server with timeouts for security and reliability
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      cachingHandler,
		ReadTimeout:  15 * time.Second, // Time to read the request
		WriteTimeout: 15 * time.Second, // Time to write the response
		IdleTimeout:  60 * time.Second, // Time to keep connections alive when idle
	}

	// Start the server in a goroutine so we can handle graceful shutdown
	serverError := make(chan error, 1)
	go func() {
		log.Printf("Starting server on http://localhost:%s", port)
		log.Printf("Press Ctrl+C to stop")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverError <- err
		}
	}()

	// Wait for interrupt signal or server error
	select {
	case err := <-serverError:
		log.Printf("Server error: %v", err)
	case <-stop:
		log.Println("Shutting down server...")

		// Log shutdown analytics event
		api.LogAnalyticsEvent("system", "shutdown", map[string]string{
			"reason": "user_interrupt",
			"time":   time.Now().Format(time.RFC3339),
		})

		// Create a context with timeout for shutdown
		ctx, cancel := context.WithTimeout(context.Background(), GracefulShutdownTimeout)
		defer cancel()

		// Attempt to gracefully shut down the server
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Error during server shutdown: %v", err)
		}
	}

	// Clean up the API server if needed
	if apiCmd != nil {
		log.Println("Shutting down API server...")
		if err := apiCmd.Process.Kill(); err != nil {
			log.Printf("Error killing API server: %v", err)
		}
	}

	log.Println("Server stopped")
}

// startAPIServerIfNeeded starts the API server if it's not already running
// Returns the command used to start the server for later cleanup
func startAPIServerIfNeeded() *exec.Cmd {
	// Start API server if it's not already running
	// This is the data source for the application
	if api.IsAPIServerRunning() {
		log.Println("API server is already running")
		return nil
	}

	apiCmd, err := api.StartAPIServer()
	if err != nil {
		log.Printf("Warning: %v", err)
		log.Println("Continuing without API server...")
		return nil
	}

	log.Println("API server started successfully")
	return apiCmd
}

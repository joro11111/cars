package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/cars-showcase/internal/api"
	"github.com/cars-showcase/internal/handlers"
	"github.com/cars-showcase/internal/router"
	"github.com/cars-showcase/internal/templates"
)

// Constants for server configuration
const (
	DefaultServerPort     = "8080" // Default port to run the server on
	MaxPortSearchAttempts = 10     // Maximum number of attempts to find an available port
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
	// Start API server if it's not already running
	// This is the data source for the application
	if api.IsAPIServerRunning() {
		log.Println("API server is already running")
	} else {
		apiCmd, err := api.StartAPIServer()
		if err != nil {
			log.Printf("Warning: %v", err)
			log.Println("Continuing without API server...")
		}

		// Clean up the API server when the application exits
		if apiCmd != nil {
			defer func() {
				log.Println("Shutting down API server...")
				if err := apiCmd.Process.Kill(); err != nil {
					log.Printf("Error killing API server: %v", err)
				}
			}()
		}
	}

	// Get current working directory for file path resolution
	rootDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting working directory: %v", err)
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

	// Find available port and start server
	port := findAvailablePort(DefaultServerPort)

	// Configure the HTTP server with timeouts for security and reliability
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second, // Time to read the request
		WriteTimeout: 15 * time.Second, // Time to write the response
		IdleTimeout:  60 * time.Second, // Time to keep connections alive when idle
	}

	// Log server startup information
	log.Printf("Starting server on http://localhost:%s", port)
	log.Printf("Press Ctrl+C to stop")

	// Start the server and log fatal errors
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

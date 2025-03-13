/*
Car Showcase Application
========================
A web application for browsing, comparing, and exploring various car models.
This application provides a user-friendly interface to view car details,
compare different models, and filter cars based on various criteria.

The application serves as the frontend for a car database, connecting to an API
for data retrieval while providing templated views for user interaction.
*/
package main

import (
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

// Constants
const (
	DefaultServerPort = "8080"
)

// isPortAvailable checks if a given port is available for use
func isPortAvailable(port string) bool {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

// findAvailablePort finds an available port starting from the given port
func findAvailablePort(startPort string) string {
	port := startPort
	for !isPortAvailable(port) {
		portNum, _ := strconv.Atoi(port)
		port = strconv.Itoa(portNum + 1)
		log.Printf("Port %s is in use, trying %s", startPort, port)
	}
	return port
}

func main() {
	// Check if API server is already running
	if api.IsAPIServerRunning() {
		log.Println("API server is already running")
	} else {
		// Start API server if needed
		apiCmd, err := api.StartAPIServer()
		if err != nil {
			log.Printf("Warning: %v", err)
			log.Println("Continuing without API server...")
		}

		// Clean up API server process when the program exits
		if apiCmd != nil {
			defer func() {
				log.Println("Shutting down API server...")
				if err := apiCmd.Process.Kill(); err != nil {
					log.Printf("Error killing API server: %v", err)
				}
			}()
		}
	}

	// Determine root directory
	rootDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting working directory: %v", err)
	}

	// Find available port
	port := findAvailablePort(DefaultServerPort)

	// Create API client
	apiClient := api.NewClient()

	// Initialize template manager
	templateDirs := []string{
		filepath.Join(rootDir, "templates"),          // Current directory
		filepath.Join(rootDir, "..", "templates"),    // One level up
		filepath.Join(rootDir, "../..", "templates"), // Two levels up (from cmd/server)
	}

	var tmplManager *templates.Manager
	for _, templateDir := range templateDirs {
		if _, err := os.Stat(templateDir); err == nil {
			log.Printf("Found templates at: %s", templateDir)
			tmplManager = templates.NewManager(templateDir)
			if err := tmplManager.LoadTemplates(); err == nil {
				break
			} else {
				log.Printf("Error loading templates from %s: %v", templateDir, err)
			}
		}
	}

	if tmplManager == nil {
		log.Fatalf("Could not find templates in any of the following directories: %v", templateDirs)
	}

	// Find static directory
	staticDirs := []string{
		filepath.Join(rootDir, "static"),          // Current directory
		filepath.Join(rootDir, "..", "static"),    // One level up
		filepath.Join(rootDir, "../..", "static"), // Two levels up (from cmd/server)
	}

	var staticDir string
	for _, dir := range staticDirs {
		if _, err := os.Stat(dir); err == nil {
			log.Printf("Found static files at: %s", dir)
			staticDir = dir
			break
		}
	}

	if staticDir == "" {
		log.Fatalf("Could not find static directory in any of the following directories: %v", staticDirs)
	}

	// Initialize handlers
	homeHandler := handlers.NewHomeHandler(apiClient, tmplManager)
	carDetailsHandler := handlers.NewCarDetailsHandler(apiClient, tmplManager)
	compareHandler := handlers.NewCompareHandler(apiClient, tmplManager)
	comparisonHandler := handlers.NewComparisonHandler(apiClient, tmplManager)
	contactHandler := handlers.NewContactHandler(tmplManager)

	// Initialize error handler
	errorHandler := handlers.NewErrorHandler(tmplManager)

	// Handler functions for specific error types
	notFoundHandler := func(w http.ResponseWriter, r *http.Request) {
		errorHandler.Handle404(w, r)
	}

	// Create an error handler for 500 errors
	serverErrorHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errorHandler.Handle500(w, r, nil)
	})

	// Initialize router with error handling
	r := router.New(router.Config{
		StaticDir: staticDir,
	}, serverErrorHandler)

	// Register routes with 404 handling
	router.RegisterHandlers(
		r,
		homeHandler.ServeHTTP,
		carDetailsHandler.ServeHTTP,
		compareHandler.ServeHTTP,
		comparisonHandler.ServeHTTP,
		contactHandler.ServeHTTP,
		notFoundHandler,
	)

	// Start server
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server starting on http://localhost:%s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}

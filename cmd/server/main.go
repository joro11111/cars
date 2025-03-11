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
	templateDir := filepath.Join(rootDir, "templates")
	tmplManager := templates.NewManager(templateDir)
	if err := tmplManager.LoadTemplates(); err != nil {
		log.Fatalf("Error loading templates: %v", err)
	}

	// Initialize handlers
	homeHandler := handlers.NewHomeHandler(apiClient, tmplManager)
	carDetailsHandler := handlers.NewCarDetailsHandler(apiClient, tmplManager)
	compareHandler := handlers.NewCompareHandler(apiClient, tmplManager)
	comparisonHandler := handlers.NewComparisonHandler(apiClient, tmplManager)

	// Initialize router
	r := router.New(router.Config{
		StaticDir: filepath.Join(rootDir, "static"),
	})

	// Register routes
	router.RegisterHandlers(
		r,
		homeHandler.ServeHTTP,
		carDetailsHandler.ServeHTTP,
		compareHandler.ServeHTTP,
		comparisonHandler.ServeHTTP,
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

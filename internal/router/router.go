/*
Package router handles the HTTP routing for the Car Showcase application.
It sets up all the routes and connects them to the appropriate handlers.
*/
package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Config holds configuration for the router
type Config struct {
	StaticDir string // Directory for static files
}

// New creates a new router with all routes configured
func New(config Config) *chi.Mux {
	r := chi.NewRouter()

	// Basic middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS middleware
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		ExposedHeaders:   []string{},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Serve static files
	fileServer := http.FileServer(http.Dir(config.StaticDir))
	r.Handle("/static/*", http.StripPrefix("/static", fileServer))

	return r
}

// RegisterHandlers adds all handlers to the router
func RegisterHandlers(
	r *chi.Mux,
	homeHandler http.HandlerFunc,
	carDetailsHandler http.HandlerFunc,
	compareHandler http.HandlerFunc,
	comparisonHandler http.HandlerFunc,
) {
	// Home page - Car listing with filters
	r.Get("/", homeHandler)

	// Car details page
	r.Get("/car/{id}", carDetailsHandler)

	// Compare car selection page
	r.Get("/compare", compareHandler)

	// Comparison results page
	r.Get("/comparison", comparisonHandler)
}

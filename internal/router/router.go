/*
Package router handles the HTTP routing for the Car Showcase application.
It sets up all the routes and connects them to the appropriate handlers.
*/
package router

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Constants
const (
	APIBaseURL = "http://localhost:3000/api" // Base URL for the API server
)

// Config holds configuration for the router
type Config struct {
	StaticDir string // Directory for static files
}

// New creates a new router with all routes configured
func New(config Config, errorHandler http.Handler) *chi.Mux {
	r := chi.NewRouter()

	// Basic middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	// Replace default recoverer with our custom one
	// r.Use(middleware.Recoverer)
	if errorHandler != nil {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer func() {
					if err := recover(); err != nil {
						log.Printf("Panic recovered: %v", err)
						w.WriteHeader(http.StatusInternalServerError)
						errorHandler.ServeHTTP(w, r)
					}
				}()
				next.ServeHTTP(w, r)
			})
		})
	} else {
		// Fall back to default recoverer if no custom handler provided
		r.Use(middleware.Recoverer)
	}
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
	contactHandler http.HandlerFunc,
	notFoundHandler http.HandlerFunc,
) {
	// Home page - Car listing with filters
	r.Get("/", homeHandler)

	// Car details page
	r.Get("/car/{id}", carDetailsHandler)

	// Compare route - handles both selection and comparison views
	r.Route("/compare", func(r chi.Router) {
		// For the base route with no parameters, show car selection
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			// If there are query parameters, route to comparison
			if len(r.URL.Query()) > 0 {
				comparisonHandler(w, r)
			} else {
				// Otherwise, show the car selection page
				compareHandler(w, r)
			}
		})
	})

	// About Us page
	r.Get("/contact", contactHandler)

	// Test routes for error handling
	r.Route("/test", func(r chi.Router) {
		// Test route for 500 error - triggers a panic
		r.Get("/500", func(w http.ResponseWriter, r *http.Request) {
			// Trigger a panic to test 500 error handling
			panic("This is a test panic to verify 500 error handling")
		})
	})

	// Image proxy for API images
	r.Get("/api/images/{filename}", func(w http.ResponseWriter, r *http.Request) {
		filename := chi.URLParam(r, "filename")
		imageURL := fmt.Sprintf("%s/images/%s", APIBaseURL, filename)

		resp, err := http.Get(imageURL)
		if err != nil {
			http.Error(w, "Failed to fetch image", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Image not found", resp.StatusCode)
			return
		}

		// Copy headers
		for k, v := range resp.Header {
			w.Header()[k] = v
		}

		// Copy the image data
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})

	// Set up a custom 404 handler for routes that don't match
	r.NotFound(notFoundHandler)
}

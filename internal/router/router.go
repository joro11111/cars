package router

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Constants for API configuration
const (
	APIBaseURL = "http://localhost:3000/api" // Base URL for the API server
)

// Config holds configuration options for the router
type Config struct {
	StaticDir string // Directory containing static files (CSS, JS, images)
}

// Router is a custom HTTP router implementation that enhances Go's built-in http.ServeMux
// with middleware support, dynamic routes, parameter extraction, and custom error handling
type Router struct {
	mux                  *http.ServeMux                    // Go's standard HTTP request multiplexer
	routes               map[string]http.Handler           // Mapping of routes to handlers
	staticDir            string                            // Directory for static files
	notFoundHandler      http.Handler                      // Custom handler for 404 Not Found errors
	errorHandler         http.Handler                      // Custom handler for 500 Server Error
	middleware           []func(http.Handler) http.Handler // Middleware stack to apply to all requests
	dynamicRouteRegexps  map[string]*regexp.Regexp         // Regular expressions for dynamic routes
	dynamicRouteHandlers map[string]http.Handler           // Handlers for dynamic routes
}

// New creates a new router with all middleware and base routes configured
// It sets up an HTTP router with standard middleware and static file handling
//
// Parameters:
// - config: Router configuration options
// - errorHandler: Custom handler for server errors
//
// Returns:
// - *Router: Configured router instance ready for registering handlers
func New(config Config, errorHandler http.Handler) *Router {
	// Create a new router instance
	r := &Router{
		mux:                  http.NewServeMux(),
		routes:               make(map[string]http.Handler),
		staticDir:            config.StaticDir,
		errorHandler:         errorHandler,
		middleware:           []func(http.Handler) http.Handler{},
		dynamicRouteRegexps:  make(map[string]*regexp.Regexp),
		dynamicRouteHandlers: make(map[string]http.Handler),
	}

	// Set up all standard middleware
	r.setupMiddleware(errorHandler)

	// Set up static file serving
	fileServer := http.FileServer(http.Dir(config.StaticDir))
	r.mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	return r
}

// pathParamKey creates a unique context key for path parameters
type pathParamKey string

// contextKey is a custom type for context keys
type contextKey string

// paramContextKey is the constant key used to store all URL parameters
const paramContextKey contextKey = "urlParams"

// paramMap is a map of parameter names to values
type paramMap map[string]string

// ServeHTTP implements the http.Handler interface for the Router
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// First check static file handler
	if strings.HasPrefix(req.URL.Path, "/static/") {
		r.mux.ServeHTTP(w, req)
		return
	}

	// Check exact path matches first
	if handler, ok := r.routes[req.URL.Path]; ok && req.Method == "GET" {
		handler.ServeHTTP(w, req)
		return
	}

	// Check dynamic routes if no exact match
	log.Printf("Checking dynamic routes for path: %s", req.URL.Path)
	for pattern, regex := range r.dynamicRouteRegexps {
		log.Printf("Trying pattern: %s with regex: %s", pattern, regex.String())
		if regex.MatchString(req.URL.Path) {
			log.Printf("Found matching pattern: %s", pattern)
			// The parameter extraction is now handled by the wrappedHandler
			r.dynamicRouteHandlers[pattern].ServeHTTP(w, req)
			return
		}
	}

	// If no handler found, serve 404
	log.Printf("No handler found for path: %s, serving 404", req.URL.Path)
	if r.notFoundHandler != nil {
		r.notFoundHandler.ServeHTTP(w, req)
	} else {
		http.NotFound(w, req)
	}
}

// GetParam extracts a path parameter from the request context
func GetParam(r *http.Request, param string) string {
	// Get the parameter map from the context
	paramsValue := r.Context().Value(paramContextKey)
	log.Printf("GetParam: looking for %q in context, found: %v", param, paramsValue)

	if paramsValue == nil {
		log.Printf("No parameters found in context")
		return ""
	}

	// Convert to parameter map
	params, ok := paramsValue.(paramMap)
	if !ok {
		log.Printf("Context value is not a paramMap: %T", paramsValue)
		return ""
	}

	// Get the parameter value
	value, exists := params[param]
	log.Printf("Parameter %q exists: %v, value: %q", param, exists, value)

	return value
}

// Use adds middleware to the router
func (r *Router) Use(middleware func(http.Handler) http.Handler) {
	r.middleware = append(r.middleware, middleware)
}

// Get registers a handler for a GET request to the given path
func (r *Router) Get(path string, handler http.Handler) {
	// Apply all middleware to the handler
	for i := len(r.middleware) - 1; i >= 0; i-- {
		handler = r.middleware[i](handler)
	}

	// Check if this is a dynamic route with URL parameters
	if strings.Contains(path, "{") && strings.Contains(path, "}") {
		// Create a pattern that we can use to match URLs
		// Convert path like "/car/{id}" to pattern info
		parts := strings.Split(path, "/")
		paramNames := []string{}

		// Create regex pattern segments
		regexParts := []string{}

		for _, part := range parts {
			if part == "" {
				continue
			}

			// Check if this part is a parameter
			if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
				// Extract parameter name without braces
				paramName := part[1 : len(part)-1]
				paramNames = append(paramNames, paramName)

				// Add a capture group to the pattern
				regexParts = append(regexParts, "([^/]+)")
			} else {
				// Regular path segment
				regexParts = append(regexParts, regexp.QuoteMeta(part))
			}
		}

		// Combine into final pattern
		patternString := "^/" + strings.Join(regexParts, "/") + "$"
		log.Printf("Created regex pattern: %s for path: %s with params: %v", patternString, path, paramNames)

		// Compile the regex
		regex, err := regexp.Compile(patternString)
		if err != nil {
			log.Printf("Error compiling regex for path %s: %v", path, err)
			// Fall back to a simple path match without parameters
			r.routes[path] = handler
			return
		}

		// Create a wrapped handler that will extract parameters
		wrappedHandler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			// Match the path against the pattern
			match := regex.FindStringSubmatch(req.URL.Path)
			if match == nil {
				http.NotFound(w, req)
				return
			}

			// Extract parameters (skipping the first match which is the full string)
			params := make(paramMap)
			for i, name := range paramNames {
				if i+1 < len(match) {
					params[name] = match[i+1]
					log.Printf("Extracted parameter %s=%s", name, match[i+1])
				}
			}

			// Store parameters in context
			ctx := context.WithValue(req.Context(), paramContextKey, params)

			// Call the original handler with updated request
			handler.ServeHTTP(w, req.WithContext(ctx))
		})

		// Store path pattern and handler
		r.dynamicRouteRegexps[path] = regex
		r.dynamicRouteHandlers[path] = wrappedHandler
	} else {
		// Regular static route
		r.routes[path] = handler
	}
}

// RegisterHandlers adds all application handlers to the router
// This centralizes route registration, making it easy to see all routes at once
//
// Parameters:
// - r: The router to register handlers on
// - homeHandler: Handler for the home page
// - carDetailsHandler: Handler for car detail pages
// - compareHandler: Handler for car selection for comparison
// - comparisonHandler: Handler for showing car comparison results
// - contactHandler: Handler for contact/about page
// - notFoundHandler: Handler for 404 not found errors
func RegisterHandlers(
	r *Router,
	homeHandler http.HandlerFunc,
	carDetailsHandler http.HandlerFunc,
	compareHandler http.HandlerFunc,
	comparisonHandler http.HandlerFunc,
	contactHandler http.HandlerFunc,
	notFoundHandler http.HandlerFunc,
) {
	// Set the not found handler
	r.notFoundHandler = notFoundHandler

	// Step 1: Main Application Routes
	// =============================

	// Home page - Car listing with filters
	r.Get("/", http.HandlerFunc(homeHandler))

	// Car details page with dynamic ID parameter
	r.Get("/car/{id}", http.HandlerFunc(carDetailsHandler))

	// Step 2: Compare Route with Conditional Logic
	// =========================================
	// Compare route - only send to comparison handler if both car1 and car2 are present
	r.Get("/compare", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get query parameters
		queryParams := r.URL.Query()
		car1Param := queryParams.Get("car1")
		car2Param := queryParams.Get("car2")
		car3Param := queryParams.Get("car3")
		car4Param := queryParams.Get("car4")

		// Only route automatically to comparison if all 4 cars are present
		if car1Param != "" && car2Param != "" && car3Param != "" && car4Param != "" {
			log.Printf("All 4 cars selected, automatically routing to comparison page")
			comparisonHandler(w, r)
		} else {
			// For car selection or when fewer than 4 cars are selected
			compareHandler(w, r)
		}
	}))

	// Also handle /comparison route (used for direct links)
	r.Get("/comparison", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always route to comparison handler, which will check for required parameters
		comparisonHandler(w, r)
	}))

	// Step 3: Additional Routes
	// =====================

	// Contact/About Us page
	r.Get("/contact", http.HandlerFunc(contactHandler))

	// Step 4: API Image Proxy
	// ====================
	// Image proxy for API images
	r.Get("/api/images/{filename}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract filename from URL parameter
		filename := GetParam(r, "filename")
		// Construct full URL to the API image
		imageURL := fmt.Sprintf("%s/images/%s", APIBaseURL, filename)

		// Fetch the image from the API server
		resp, err := http.Get(imageURL)
		if err != nil {
			http.Error(w, "Failed to fetch image", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		// Check if the image was found
		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Image not found", resp.StatusCode)
			return
		}

		// Copy headers from API response
		for k, v := range resp.Header {
			w.Header()[k] = v
		}

		// Set status code and copy the image data
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}))

	// Step 5: Static Files
	// ================
	// Static files are handled automatically by the router middleware
}

// Middleware implementations
// =========================

// requestIDMiddleware adds a unique ID to each request
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := generateRequestID()
		ctx := context.WithValue(r.Context(), requestIDKey("requestID"), id)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// generateRequestID creates a simple random string to use as request ID
func generateRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp in case of crypto random failure
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// requestIDKey type for request ID context key
type requestIDKey string

// realIPMiddleware extracts real IP from headers
func realIPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.Header.Get("X-Real-IP")
		if ip == "" {
			ip = r.Header.Get("X-Forwarded-For")
		}
		if ip == "" {
			ip = r.RemoteAddr
		}
		ctx := context.WithValue(r.Context(), realIPKey("realIP"), ip)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// realIPKey type for real IP context key
type realIPKey string

// loggerMiddleware logs request details
func loggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a custom response writer that captures the status code
		crw := &customResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(crw, r)

		// Calculate duration
		duration := time.Since(start)

		// Log the request details
		log.Printf(
			"[%s] %s %s %d %s",
			r.Method,
			r.RequestURI,
			r.RemoteAddr,
			crw.statusCode,
			duration,
		)
	})
}

// customResponseWriter is a wrapper for http.ResponseWriter that captures the status code
type customResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code
func (crw *customResponseWriter) WriteHeader(code int) {
	crw.statusCode = code
	crw.ResponseWriter.WriteHeader(code)
}

// recovererMiddleware provides panic recovery
func recovererMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// timeoutMiddleware sets a timeout for request processing
func timeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// corsMiddleware adds CORS headers to responses
func corsMiddleware(allowedOrigins, allowedMethods, allowedHeaders []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Set CORS headers
			origin := r.Header.Get("Origin")

			// Check if origin is allowed
			allowedOrigin := "*"
			if len(allowedOrigins) > 0 && allowedOrigins[0] != "*" {
				for _, allowed := range allowedOrigins {
					if allowed == origin {
						allowedOrigin = origin
						break
					}
				}
			}

			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", strings.Join(allowedMethods, ", "))
			w.Header().Set("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ", "))
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "300")

			// Handle preflight OPTIONS requests
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// setupMiddleware configures all standard middleware for the router
func (r *Router) setupMiddleware(errorHandler http.Handler) {
	// Add request ID middleware
	r.Use(requestIDMiddleware)

	// Add real IP middleware
	r.Use(realIPMiddleware)

	// Add logger middleware
	r.Use(loggerMiddleware)

	// Add error recovery middleware with custom or default handler
	if errorHandler != nil {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				defer func() {
					if err := recover(); err != nil {
						// Log the panic details for debugging
						log.Printf("Panic recovered: %v", err)
						// Set appropriate status code
						w.WriteHeader(http.StatusInternalServerError)
						// Serve custom error page
						errorHandler.ServeHTTP(w, req)
					}
				}()
				// Continue to next handler if no panic occurs
				next.ServeHTTP(w, req)
			})
		})
	} else {
		// Fall back to default recoverer if no custom handler provided
		r.Use(recovererMiddleware)
	}

	// Add timeout middleware
	r.Use(timeoutMiddleware(60 * time.Second))

	// Add CORS middleware
	r.Use(corsMiddleware([]string{"*"}, []string{"GET", "POST"}, []string{"Accept", "Content-Type"}))
}

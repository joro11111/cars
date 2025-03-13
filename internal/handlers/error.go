package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/cars-showcase/internal/templates"
)

// Error codes and messages
const (
	StatusInternalServerError = 500
	StatusNotFound            = 404
	StatusBadRequest          = 400
	StatusUnauthorized        = 401
	StatusForbidden           = 403
)

// ErrorData holds the data for the error template
type ErrorData struct {
	StatusCode   int
	ErrorTitle   string
	ErrorMessage string
	CurrentYear  int
}

// ErrorHandler handles HTTP errors
type ErrorHandler struct {
	TemplateManager *templates.Manager
}

// NewErrorHandler creates a new error handler
func NewErrorHandler(tmplManager *templates.Manager) *ErrorHandler {
	return &ErrorHandler{
		TemplateManager: tmplManager,
	}
}

// HandleError renders an error page for the given error
func (h *ErrorHandler) HandleError(w http.ResponseWriter, r *http.Request, statusCode int, errTitle, errMessage string) {
	// Log the error
	log.Printf("Error %d: %s - %s - URL: %s", statusCode, errTitle, errMessage, r.URL.String())

	// Prepare data for the error template
	data := ErrorData{
		StatusCode:   statusCode,
		ErrorTitle:   errTitle,
		ErrorMessage: errMessage,
		CurrentYear:  getCurrentYear(),
	}

	// Set the correct status code
	w.WriteHeader(statusCode)

	// Render the error template
	err := h.TemplateManager.RenderTemplateToResponse(w, "error.html", data)
	if err != nil {
		// If rendering the template fails, fall back to a simple error message
		log.Printf("Failed to render error template: %v", err)
		http.Error(w, errMessage, statusCode)
	}
}

// Handle404 handles 404 Not Found errors
func (h *ErrorHandler) Handle404(w http.ResponseWriter, r *http.Request) {
	h.HandleError(w, r, StatusNotFound, "Not Found", "The page you requested could not be found.")
}

// Handle500 handles 500 Internal Server Error errors
func (h *ErrorHandler) Handle500(w http.ResponseWriter, r *http.Request, err error) {
	errMsg := "An unexpected error occurred on the server."
	if err != nil {
		log.Printf("Internal Server Error: %v", err)
	}
	h.HandleError(w, r, StatusInternalServerError, "Internal Server Error", errMsg)
}

// Error recovery middleware to convert panics to 500 errors
func (h *ErrorHandler) RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				h.Handle500(w, r, nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// getCurrentYear returns the current year (utility function for templates)
func getCurrentYear() int {
	return time.Now().Year()
}

// ServeHTTP implements the http.Handler interface
func (h *ErrorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.Handle500(w, r, nil)
}

// HandleErrorWithStatus returns a handler function that renders an error page
// with the given status code, title, and message
func (h *ErrorHandler) HandleErrorWithStatus(statusCode int, errTitle, errMessage string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.HandleError(w, r, statusCode, errTitle, errMessage)
	}
}

// HandleInternalServerError returns a handler function for 500 errors
func (h *ErrorHandler) HandleInternalServerError(err error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.Handle500(w, r, err)
	}
}

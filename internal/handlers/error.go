package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/cars-showcase/internal/templates"
)

const (
	StatusInternalServerError = 500
	StatusNotFound            = 404
	StatusBadRequest          = 400
	StatusUnauthorized        = 401
	StatusForbidden           = 403
)

type ErrorData struct {
	StatusCode   int
	ErrorTitle   string
	ErrorMessage string
	CurrentYear  int
}

type ErrorHandler struct {
	TemplateManager *templates.Manager
}

func NewErrorHandler(tmplManager *templates.Manager) *ErrorHandler {
	return &ErrorHandler{
		TemplateManager: tmplManager,
	}
}

func (h *ErrorHandler) HandleError(w http.ResponseWriter, r *http.Request, statusCode int, errTitle, errMessage string) {
	log.Printf("Error %d: %s - %s - URL: %s", statusCode, errTitle, errMessage, r.URL.String())

	data := ErrorData{
		StatusCode:   statusCode,
		ErrorTitle:   errTitle,
		ErrorMessage: errMessage,
		CurrentYear:  getCurrentYear(),
	}

	w.WriteHeader(statusCode)

	err := h.TemplateManager.RenderTemplateToResponse(w, "error.html", data)
	if err != nil {
		log.Printf("Failed to render error template: %v", err)
		http.Error(w, errMessage, statusCode)
	}
}

func (h *ErrorHandler) Handle404(w http.ResponseWriter, r *http.Request) {
	h.HandleError(w, r, StatusNotFound, "Not Found", "The page you requested could not be found.")
}

func (h *ErrorHandler) Handle500(w http.ResponseWriter, r *http.Request, err error) {
	errMsg := "An unexpected error occurred on the server."
	if err != nil {
		log.Printf("Internal Server Error: %v", err)
	}
	h.HandleError(w, r, StatusInternalServerError, "Internal Server Error", errMsg)
}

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

func getCurrentYear() int {
	return time.Now().Year()
}

func (h *ErrorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.Handle500(w, r, nil)
}

func (h *ErrorHandler) HandleErrorWithStatus(statusCode int, errTitle, errMessage string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.HandleError(w, r, statusCode, errTitle, errMessage)
	}
}

func (h *ErrorHandler) HandleInternalServerError(err error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.Handle500(w, r, err)
	}
}

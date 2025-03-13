/*
Package handlers contains HTTP handlers for the Car Showcase application.
*/
package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/cars-showcase/internal/templates"
)

// ContactHandler handles requests for the contact page
type ContactHandler struct {
	TemplateManager *templates.Manager
	ErrorHandler    *ErrorHandler
}

// NewContactHandler creates a new contact handler
func NewContactHandler(tmplManager *templates.Manager) *ContactHandler {
	return &ContactHandler{
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
	}
}

// ServeHTTP handles HTTP requests for the contact page
func (h *ContactHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Prepare data for template
	data := struct {
		CurrentYear int
	}{
		CurrentYear: time.Now().Year(),
	}

	// Render template
	err := h.TemplateManager.RenderTemplateToResponse(w, "contact.html", data)
	if err != nil {
		log.Printf("Error rendering contact template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

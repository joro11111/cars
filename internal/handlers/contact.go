/*
Package handlers contains HTTP handlers for the Car Showcase application.
*/
package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/cars-showcase/internal/models"
	"github.com/cars-showcase/internal/templates"
)

// ContactHandler handles requests for the about us page
type ContactHandler struct {
	TemplateManager *templates.Manager
}

// NewContactHandler creates a new about us page handler
func NewContactHandler(tmplManager *templates.Manager) *ContactHandler {
	return &ContactHandler{
		TemplateManager: tmplManager,
	}
}

// ServeHTTP handles HTTP requests for the about us page
func (h *ContactHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Prepare data for template
	data := models.PageData{
		CurrentYear: time.Now().Year(),
	}

	// Render template
	err := h.TemplateManager.RenderTemplateToResponse(w, "contact.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

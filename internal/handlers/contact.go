package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/cars-showcase/internal/templates"
)

type ContactHandler struct {
	TemplateManager *templates.Manager
	ErrorHandler    *ErrorHandler
}

func NewContactHandler(tmplManager *templates.Manager) *ContactHandler {
	return &ContactHandler{
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
	}
}

func (h *ContactHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data := struct {
		CurrentYear int
	}{
		CurrentYear: time.Now().Year(),
	}

	err := h.TemplateManager.RenderTemplateToResponse(w, "contact.html", data)
	if err != nil {
		log.Printf("Error rendering contact template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

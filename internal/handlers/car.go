package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/cars-showcase/internal/api"
	"github.com/cars-showcase/internal/models"
	"github.com/cars-showcase/internal/templates"
	"github.com/go-chi/chi/v5"
)

// CarDetailsHandler handles requests for the car details page
type CarDetailsHandler struct {
	APIClient       *api.Client
	TemplateManager *templates.Manager
	ErrorHandler    *ErrorHandler
}

// NewCarDetailsHandler creates a new car details handler
func NewCarDetailsHandler(apiClient *api.Client, tmplManager *templates.Manager) *CarDetailsHandler {
	return &CarDetailsHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
	}
}

// ServeHTTP handles HTTP requests for the car details page
func (h *CarDetailsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Get car ID from URL parameters
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request", "Invalid car ID")
		return
	}

	// Fetch car details
	car, err := h.APIClient.GetCarByID(id)
	if err != nil {
		log.Printf("Error fetching car with ID %d: %v", id, err)
		h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car not found")
		return
	}

	// Fetch manufacturer details
	manufacturer, err := h.APIClient.GetManufacturer(car.ManufacturerID)
	if err != nil {
		log.Printf("Error fetching manufacturer with ID %d: %v", car.ManufacturerID, err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	// Fetch category details
	category, err := h.APIClient.GetCategory(car.CategoryID)
	if err != nil {
		log.Printf("Error fetching category with ID %d: %v", car.CategoryID, err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	// Prepare data for template
	data := struct {
		Car          models.CarModel
		Manufacturer models.Manufacturer
		Category     models.Category
		CurrentYear  int
	}{
		Car:          car,
		Manufacturer: manufacturer,
		Category:     category,
		CurrentYear:  time.Now().Year(),
	}

	// Render template
	err = h.TemplateManager.RenderTemplateToResponse(w, "car_details.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

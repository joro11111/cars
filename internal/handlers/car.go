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
}

// NewCarDetailsHandler creates a new car details handler
func NewCarDetailsHandler(apiClient *api.Client, tmplManager *templates.Manager) *CarDetailsHandler {
	return &CarDetailsHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
	}
}

// ServeHTTP handles HTTP requests for the car details page
func (h *CarDetailsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Get car ID from URL parameters
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid car ID", http.StatusBadRequest)
		return
	}

	// Fetch car details
	car, err := h.APIClient.GetCarByID(id)
	if err != nil {
		log.Printf("Error fetching car with ID %d: %v", id, err)
		http.Error(w, "Car not found", http.StatusNotFound)
		return
	}

	// Fetch manufacturer details
	manufacturer, err := h.APIClient.GetManufacturer(car.ManufacturerID)
	if err != nil {
		log.Printf("Error fetching manufacturer with ID %d: %v", car.ManufacturerID, err)
		http.Error(w, "Manufacturer not found", http.StatusNotFound)
		return
	}

	// Fetch category details
	category, err := h.APIClient.GetCategory(car.CategoryID)
	if err != nil {
		log.Printf("Error fetching category with ID %d: %v", car.CategoryID, err)
		http.Error(w, "Category not found", http.StatusNotFound)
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
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

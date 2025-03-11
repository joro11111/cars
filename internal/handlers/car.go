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

	// Fetch manufacturers for linking the manufacturer name
	manufacturers, err := h.APIClient.GetManufacturers()
	if err != nil {
		log.Printf("Error fetching manufacturers: %v", err)
		// Continue with empty manufacturers list
		manufacturers = []models.Manufacturer{}
	}

	// Fetch categories for linking the category name
	categories, err := h.APIClient.GetCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		// Continue with empty categories list
		categories = []models.Category{}
	}

	// Find manufacturer and category names
	var manufacturerName, categoryName string

	for _, m := range manufacturers {
		if m.ID == car.ManufacturerID {
			manufacturerName = m.Name
			break
		}
	}

	for _, c := range categories {
		if c.ID == car.CategoryID {
			categoryName = c.Name
			break
		}
	}

	// Prepare data for template
	data := struct {
		Car              models.CarModel
		ManufacturerName string
		CategoryName     string
		CurrentYear      int
	}{
		Car:              car,
		ManufacturerName: manufacturerName,
		CategoryName:     categoryName,
		CurrentYear:      time.Now().Year(),
	}

	// Render template
	err = h.TemplateManager.RenderTemplateToResponse(w, "car_details.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

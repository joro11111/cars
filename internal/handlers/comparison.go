package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/cars-showcase/internal/api"
	"github.com/cars-showcase/internal/models"
	"github.com/cars-showcase/internal/templates"
)

// CompareHandler handles requests for the car selection page for comparison
type CompareHandler struct {
	APIClient       *api.Client
	TemplateManager *templates.Manager
}

// NewCompareHandler creates a new compare handler
func NewCompareHandler(apiClient *api.Client, tmplManager *templates.Manager) *CompareHandler {
	return &CompareHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
	}
}

// ServeHTTP handles HTTP requests for the compare page
func (h *CompareHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Fetch all cars
	cars, err := h.APIClient.GetCars()
	if err != nil {
		log.Printf("Error fetching cars: %v", err)
		http.Error(w, "Failed to fetch cars", http.StatusInternalServerError)
		return
	}

	// Fetch manufacturers
	manufacturers, err := h.APIClient.GetManufacturers()
	if err != nil {
		log.Printf("Error fetching manufacturers: %v", err)
		manufacturers = []models.Manufacturer{}
	}

	// Fetch categories
	categories, err := h.APIClient.GetCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		categories = []models.Category{}
	}

	// Prepare data for template
	data := models.PageData{
		Cars:          cars,
		Manufacturers: manufacturers,
		Categories:    categories,
		CurrentYear:   time.Now().Year(),
	}

	// Render template
	err = h.TemplateManager.RenderTemplateToResponse(w, "compare.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

// ComparisonHandler handles requests for the comparison results page
type ComparisonHandler struct {
	APIClient       *api.Client
	TemplateManager *templates.Manager
}

// NewComparisonHandler creates a new comparison handler
func NewComparisonHandler(apiClient *api.Client, tmplManager *templates.Manager) *ComparisonHandler {
	return &ComparisonHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
	}
}

// ServeHTTP handles HTTP requests for the comparison page
func (h *ComparisonHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Get car IDs from query parameters
	car1IDParam := r.URL.Query().Get("car1")
	car2IDParam := r.URL.Query().Get("car2")

	if car1IDParam == "" || car2IDParam == "" {
		http.Redirect(w, r, "/compare", http.StatusSeeOther)
		return
	}

	car1ID, err := strconv.Atoi(car1IDParam)
	if err != nil {
		http.Error(w, "Invalid car ID for car 1", http.StatusBadRequest)
		return
	}

	car2ID, err := strconv.Atoi(car2IDParam)
	if err != nil {
		http.Error(w, "Invalid car ID for car 2", http.StatusBadRequest)
		return
	}

	// Fetch car details
	car1, err := h.APIClient.GetCarByID(car1ID)
	if err != nil {
		log.Printf("Error fetching car with ID %d: %v", car1ID, err)
		http.Error(w, "Car 1 not found", http.StatusNotFound)
		return
	}

	car2, err := h.APIClient.GetCarByID(car2ID)
	if err != nil {
		log.Printf("Error fetching car with ID %d: %v", car2ID, err)
		http.Error(w, "Car 2 not found", http.StatusNotFound)
		return
	}

	// Fetch manufacturers
	manufacturers, err := h.APIClient.GetManufacturers()
	if err != nil {
		log.Printf("Error fetching manufacturers: %v", err)
		manufacturers = []models.Manufacturer{}
	}

	// Fetch categories
	categories, err := h.APIClient.GetCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		categories = []models.Category{}
	}

	// Create a map of cars for comparison
	comparisonCars := map[string]models.CarModel{
		"car1": car1,
		"car2": car2,
	}

	// Prepare data for template
	data := models.PageData{
		ComparisonCars: comparisonCars,
		Manufacturers:  manufacturers,
		Categories:     categories,
		CurrentYear:    time.Now().Year(),
	}

	// Render template
	err = h.TemplateManager.RenderTemplateToResponse(w, "comparison.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

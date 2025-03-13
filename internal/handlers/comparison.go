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
	ErrorHandler    *ErrorHandler
}

// NewCompareHandler creates a new compare handler
func NewCompareHandler(apiClient *api.Client, tmplManager *templates.Manager) *CompareHandler {
	return &CompareHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
	}
}

// ServeHTTP handles HTTP requests for the compare page
func (h *CompareHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Fetch all cars
	cars, err := h.APIClient.GetCars()
	if err != nil {
		log.Printf("Error fetching cars: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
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
	data := struct {
		Cars          []models.CarModel
		Manufacturers []models.Manufacturer
		Categories    []models.Category
		Error         string
		CurrentYear   int
	}{
		Cars:          cars,
		Manufacturers: manufacturers,
		Categories:    categories,
		CurrentYear:   time.Now().Year(),
	}

	// Render template
	err = h.TemplateManager.RenderTemplateToResponse(w, "compare.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

// ComparisonHandler handles requests for the comparison results page
type ComparisonHandler struct {
	APIClient       *api.Client
	TemplateManager *templates.Manager
	ErrorHandler    *ErrorHandler
}

// NewComparisonHandler creates a new comparison handler
func NewComparisonHandler(apiClient *api.Client, tmplManager *templates.Manager) *ComparisonHandler {
	return &ComparisonHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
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
		h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request", "Invalid car ID for car 1")
		return
	}

	car2ID, err := strconv.Atoi(car2IDParam)
	if err != nil {
		h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request", "Invalid car ID for car 2")
		return
	}

	// Fetch car details
	car1, err := h.APIClient.GetCarByID(car1ID)
	if err != nil {
		log.Printf("Error fetching car with ID %d: %v", car1ID, err)
		h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car 1 not found")
		return
	}

	car2, err := h.APIClient.GetCarByID(car2ID)
	if err != nil {
		log.Printf("Error fetching car with ID %d: %v", car2ID, err)
		h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car 2 not found")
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

	// Find manufacturer and category names
	var manufacturer1Name, manufacturer2Name, category1Name, category2Name string
	var manufacturer1Country, manufacturer2Country string
	var manufacturer1FoundingYear, manufacturer2FoundingYear int

	for _, m := range manufacturers {
		if m.ID == car1.ManufacturerID {
			manufacturer1Name = m.Name
			manufacturer1Country = m.Country
			manufacturer1FoundingYear = m.FoundingYear
		}
		if m.ID == car2.ManufacturerID {
			manufacturer2Name = m.Name
			manufacturer2Country = m.Country
			manufacturer2FoundingYear = m.FoundingYear
		}
	}

	for _, c := range categories {
		if c.ID == car1.CategoryID {
			category1Name = c.Name
		}
		if c.ID == car2.CategoryID {
			category2Name = c.Name
		}
	}

	// Prepare data for template
	data := struct {
		Car1                         models.CarModel
		Car2                         models.CarModel
		Manufacturer1Name            string
		Manufacturer2Name            string
		Category1Name                string
		Category2Name                string
		Car1ManufacturerCountry      string
		Car2ManufacturerCountry      string
		Car1ManufacturerFoundingYear int
		Car2ManufacturerFoundingYear int
		CurrentYear                  int
	}{
		Car1:                         car1,
		Car2:                         car2,
		Manufacturer1Name:            manufacturer1Name,
		Manufacturer2Name:            manufacturer2Name,
		Category1Name:                category1Name,
		Category2Name:                category2Name,
		Car1ManufacturerCountry:      manufacturer1Country,
		Car2ManufacturerCountry:      manufacturer2Country,
		Car1ManufacturerFoundingYear: manufacturer1FoundingYear,
		Car2ManufacturerFoundingYear: manufacturer2FoundingYear,
		CurrentYear:                  time.Now().Year(),
	}

	// Render template
	err = h.TemplateManager.RenderTemplateToResponse(w, "comparison.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

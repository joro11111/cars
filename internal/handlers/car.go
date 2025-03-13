package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/cars-showcase/internal/api"
	"github.com/cars-showcase/internal/models"
	"github.com/cars-showcase/internal/router"
	"github.com/cars-showcase/internal/templates"
)

// CarDetailsHandler is responsible for handling requests to view detailed information about a car
// It fetches car data from the API and renders it using the template system
type CarDetailsHandler struct {
	APIClient       *api.Client        // Client for making API requests
	TemplateManager *templates.Manager // Manager for rendering templates
	ErrorHandler    *ErrorHandler      // Handler for error cases
}

// NewCarDetailsHandler creates a new instance of CarDetailsHandler with required dependencies
// Parameters:
// - apiClient: Client for API communication
// - tmplManager: Template manager for rendering HTML
//
// Returns:
// - *CarDetailsHandler: A new car details handler
func NewCarDetailsHandler(apiClient *api.Client, tmplManager *templates.Manager) *CarDetailsHandler {
	return &CarDetailsHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
	}
}

// ServeHTTP handles HTTP requests for the car details page
// It extracts the car ID from the URL, fetches the car data from the API,
// and renders the car details template with the appropriate data
//
// Parameters:
// - w: HTTP response writer
// - r: HTTP request
func (h *CarDetailsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("Car details request for path: %s", r.URL.Path)

	// Extract car ID from the URL parameters
	idParam := router.GetParam(r, "id")
	log.Printf("Extracted ID parameter: %q", idParam)

	// Convert the ID string to an integer
	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.Printf("Error converting ID to integer: %v", err)
		h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request", "Invalid car ID")
		return
	}

	log.Printf("Converted ID: %d", id)

	// Fetch the car data from the API
	car, err := h.APIClient.GetCarByID(id)
	if err != nil {
		log.Printf("Error fetching car with ID %d: %v", id, err)
		h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car not found")
		return
	}

	// Fetch manufacturer information
	manufacturer, err := h.APIClient.GetManufacturer(car.ManufacturerID)
	if err != nil {
		log.Printf("Error fetching manufacturer with ID %d: %v", car.ManufacturerID, err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	// Fetch category information
	category, err := h.APIClient.GetCategory(car.CategoryID)
	if err != nil {
		log.Printf("Error fetching category with ID %d: %v", car.CategoryID, err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	// Prepare data for the template
	data := struct {
		Car          models.CarModel     // The car being displayed
		Manufacturer models.Manufacturer // The car's manufacturer
		Category     models.Category     // The car's category
		CurrentYear  int                 // Current year for age calculations
	}{
		Car:          car,
		Manufacturer: manufacturer,
		Category:     category,
		CurrentYear:  time.Now().Year(),
	}

	// Render the template with the car data
	err = h.TemplateManager.RenderTemplateToResponse(w, "car_details.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"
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

	// Try to extract car ID from multiple sources
	var idParam string

	// First try the router context parameter
	idParam = router.GetParam(r, "id")
	log.Printf("ID from context: %q", idParam)

	// If empty, try from Form values
	if idParam == "" {
		r.ParseForm()
		idParam = r.Form.Get("id")
		log.Printf("ID from form: %q", idParam)
	}

	// If still empty, try to extract from URL path directly
	if idParam == "" {
		// URL path should be like /car/123
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) > 2 {
			idParam = parts[2]
			log.Printf("ID from URL path: %q", idParam)
		}
	}

	log.Printf("Final ID parameter: %q", idParam)

	// Convert the ID string to an integer
	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.Printf("Error converting ID to integer: %v", err)
		h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request", "Invalid car ID")
		return
	}

	log.Printf("Converted ID: %d", id)

	// Track user view in background
	userID := getUserID(r, w)
	h.APIClient.BackgroundAnalytics(userID, "view_car", map[string]string{
		"car_id": idParam,
	})

	// Use the asynchronous method to fetch car details, manufacturer, and category concurrently
	car, manufacturer, category, err := h.APIClient.FetchCarDetailsAsync(id)
	if err != nil {
		log.Printf("Error fetching car details: %v", err)
		if err.Error() == "error fetching car: failed to fetch cars: API request failed" {
			h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car not found")
		} else {
			h.ErrorHandler.Handle500(w, r, err)
		}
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

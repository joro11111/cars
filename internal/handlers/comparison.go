package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cars-showcase/internal/api"
	"github.com/cars-showcase/internal/models"
	"github.com/cars-showcase/internal/templates"
)

type CompareHandler struct {
	APIClient       *api.Client
	TemplateManager *templates.Manager
	ErrorHandler    *ErrorHandler
}

func NewCompareHandler(apiClient *api.Client, tmplManager *templates.Manager) *CompareHandler {
	return &CompareHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
	}
}

func (h *CompareHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Get query parameters for car selection
	queryParams := r.URL.Query()
	car1Param := queryParams.Get("car1")
	car2Param := queryParams.Get("car2")
	car3Param := queryParams.Get("car3")
	car4Param := queryParams.Get("car4")
	deselectParam := queryParams.Get("deselect")
	// New parameter to know if we came from comparison URL directly
	fromComparisonParam := queryParams.Get("fromComparison")

	// Log incoming request for debugging
	log.Printf("Compare page request: car1=%s, car2=%s, car3=%s, car4=%s, deselect=%s, fromComparison=%s",
		car1Param, car2Param, car3Param, car4Param, deselectParam, fromComparisonParam)

	// Process deselection if requested
	if deselectParam == "1" {
		// Keep other cars if they exist, remove car1
		redirectURL := "/compare"
		params := []string{}
		if car2Param != "" {
			params = append(params, "car2="+car2Param)
		}
		if car3Param != "" {
			params = append(params, "car3="+car3Param)
		}
		if car4Param != "" {
			params = append(params, "car4="+car4Param)
		}
		if len(params) > 0 {
			redirectURL += "?" + strings.Join(params, "&")
		}
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	} else if deselectParam == "2" {
		// Keep other cars if they exist, remove car2
		redirectURL := "/compare"
		params := []string{}
		if car1Param != "" {
			params = append(params, "car1="+car1Param)
		}
		if car3Param != "" {
			params = append(params, "car3="+car3Param)
		}
		if car4Param != "" {
			params = append(params, "car4="+car4Param)
		}
		if len(params) > 0 {
			redirectURL += "?" + strings.Join(params, "&")
		}
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	} else if deselectParam == "3" {
		// Keep other cars if they exist, remove car3
		redirectURL := "/compare"
		params := []string{}
		if car1Param != "" {
			params = append(params, "car1="+car1Param)
		}
		if car2Param != "" {
			params = append(params, "car2="+car2Param)
		}
		if car4Param != "" {
			params = append(params, "car4="+car4Param)
		}
		if len(params) > 0 {
			redirectURL += "?" + strings.Join(params, "&")
		}
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	} else if deselectParam == "4" {
		// Keep other cars if they exist, remove car4
		redirectURL := "/compare"
		params := []string{}
		if car1Param != "" {
			params = append(params, "car1="+car1Param)
		}
		if car2Param != "" {
			params = append(params, "car2="+car2Param)
		}
		if car3Param != "" {
			params = append(params, "car3="+car3Param)
		}
		if len(params) > 0 {
			redirectURL += "?" + strings.Join(params, "&")
		}
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	}

	// Check if all 4 car slots are filled, if so, automatically redirect to comparison
	if car1Param != "" && car2Param != "" && car3Param != "" && car4Param != "" {
		// All 4 cars are selected, automatically redirect to comparison
		redirectURL := fmt.Sprintf("/comparison?car1=%s&car2=%s&car3=%s&car4=%s",
			car1Param, car2Param, car3Param, car4Param)
		log.Printf("All 4 cars selected, automatically redirecting to comparison: %s", redirectURL)
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	}

	// If this is a direct access to the compare URL with car parameters from comparison page,
	// we shouldn't automatically redirect again to prevent infinite loops
	if fromComparisonParam == "" && car1Param != "" && car2Param != "" && (car3Param != "" || car4Param != "") {
		// We have 2-3 cars, but we're not coming from the comparison page
		// Check if this might be a direct selection that should continue in the comparison page
		log.Printf("Multiple cars selected, but not redirecting automatically as we're not coming from the comparison page")
	}

	// Fetch all cars for display
	cars, err := h.APIClient.GetCars()
	if err != nil {
		log.Printf("Error fetching cars: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	manufacturers, err := h.APIClient.GetManufacturers()
	if err != nil {
		log.Printf("Error fetching manufacturers: %v", err)
		manufacturers = []models.Manufacturer{}
	}

	categories, err := h.APIClient.GetCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		categories = []models.Category{}
	}

	// Variables to store selected car details
	var selectedCar1, selectedCar2, selectedCar3, selectedCar4 *models.CarModel
	var selectedCar1ID, selectedCar2ID, selectedCar3ID, selectedCar4ID int

	// Get details for car 1 if selected
	if car1Param != "" {
		car1ID, err := strconv.Atoi(car1Param)
		if err != nil {
			log.Printf("Error converting car1 parameter to integer: %v", err)
		} else {
			car, err := h.APIClient.GetCarByID(car1ID)
			if err != nil {
				log.Printf("Error fetching car with ID %d: %v", car1ID, err)
			} else {
				selectedCar1 = &car
				selectedCar1ID = car1ID
				log.Printf("Successfully selected car 1: %s (ID: %d)", car.Name, car1ID)
			}
		}
	}

	// Get details for car 2 if selected
	if car2Param != "" {
		car2ID, err := strconv.Atoi(car2Param)
		if err != nil {
			log.Printf("Error converting car2 parameter to integer: %v", err)
		} else {
			car, err := h.APIClient.GetCarByID(car2ID)
			if err != nil {
				log.Printf("Error fetching car with ID %d: %v", car2ID, err)
			} else {
				selectedCar2 = &car
				selectedCar2ID = car2ID
				log.Printf("Successfully selected car 2: %s (ID: %d)", car.Name, car2ID)
			}
		}
	}

	// Get details for car 3 if selected
	if car3Param != "" {
		car3ID, err := strconv.Atoi(car3Param)
		if err != nil {
			log.Printf("Error converting car3 parameter to integer: %v", err)
		} else {
			car, err := h.APIClient.GetCarByID(car3ID)
			if err != nil {
				log.Printf("Error fetching car with ID %d: %v", car3ID, err)
			} else {
				selectedCar3 = &car
				selectedCar3ID = car3ID
				log.Printf("Successfully selected car 3: %s (ID: %d)", car.Name, car3ID)
			}
		}
	}

	// Get details for car 4 if selected
	if car4Param != "" {
		car4ID, err := strconv.Atoi(car4Param)
		if err != nil {
			log.Printf("Error converting car4 parameter to integer: %v", err)
		} else {
			car, err := h.APIClient.GetCarByID(car4ID)
			if err != nil {
				log.Printf("Error fetching car with ID %d: %v", car4ID, err)
			} else {
				selectedCar4 = &car
				selectedCar4ID = car4ID
				log.Printf("Successfully selected car 4: %s (ID: %d)", car.Name, car4ID)
			}
		}
	}

	// Prepare template data with selection state
	data := struct {
		Cars           []models.CarModel
		Manufacturers  []models.Manufacturer
		Categories     []models.Category
		SelectedCar1   *models.CarModel
		SelectedCar2   *models.CarModel
		SelectedCar3   *models.CarModel
		SelectedCar4   *models.CarModel
		SelectedCar1ID int
		SelectedCar2ID int
		SelectedCar3ID int
		SelectedCar4ID int
		Error          string
		CurrentYear    int
	}{
		Cars:           cars,
		Manufacturers:  manufacturers,
		Categories:     categories,
		SelectedCar1:   selectedCar1,
		SelectedCar2:   selectedCar2,
		SelectedCar3:   selectedCar3,
		SelectedCar4:   selectedCar4,
		SelectedCar1ID: selectedCar1ID,
		SelectedCar2ID: selectedCar2ID,
		SelectedCar3ID: selectedCar3ID,
		SelectedCar4ID: selectedCar4ID,
		CurrentYear:    time.Now().Year(),
	}

	log.Printf("Rendering compare page with selectedCar1ID=%d, selectedCar2ID=%d, selectedCar3ID=%d, selectedCar4ID=%d",
		selectedCar1ID, selectedCar2ID, selectedCar3ID, selectedCar4ID)

	err = h.TemplateManager.RenderTemplateToResponse(w, "compare.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

type ComparisonHandler struct {
	APIClient       *api.Client
	TemplateManager *templates.Manager
	ErrorHandler    *ErrorHandler
}

func NewComparisonHandler(apiClient *api.Client, tmplManager *templates.Manager) *ComparisonHandler {
	return &ComparisonHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
	}
}

func (h *ComparisonHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("Comparison request for path: %s with query: %s", r.URL.Path, r.URL.RawQuery)

	queryParams := r.URL.Query()
	log.Printf("All query parameters: %v", queryParams)

	car1IDParam := queryParams.Get("car1")
	car2IDParam := queryParams.Get("car2")
	car3IDParam := queryParams.Get("car3")
	car4IDParam := queryParams.Get("car4")

	log.Printf("Extracted car parameters: car1=%q, car2=%q, car3=%q, car4=%q",
		car1IDParam, car2IDParam, car3IDParam, car4IDParam)

	// Check we have at least 2 cars for comparison
	selectedCarCount := 0
	if car1IDParam != "" {
		selectedCarCount++
	}
	if car2IDParam != "" {
		selectedCarCount++
	}
	if car3IDParam != "" {
		selectedCarCount++
	}
	if car4IDParam != "" {
		selectedCarCount++
	}

	if selectedCarCount < 2 {
		log.Printf("Not enough cars selected (only %d), redirecting to car selection page", selectedCarCount)
		http.Redirect(w, r, "/compare", http.StatusSeeOther)
		return
	}

	// Process car1
	var car1 models.CarModel
	var car1ID int
	var err error
	if car1IDParam != "" {
		car1ID, err = strconv.Atoi(car1IDParam)
		if err != nil {
			log.Printf("Error converting car1 ID %q to integer: %v", car1IDParam, err)
			h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request",
				fmt.Sprintf("Invalid car ID for car 1: %q is not a valid number", car1IDParam))
			return
		}

		car1, err = h.APIClient.GetCarByID(car1ID)
		if err != nil {
			log.Printf("Error fetching car with ID %d: %v", car1ID, err)
			h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car 1 not found")
			return
		}
	}

	// Process car2
	var car2 models.CarModel
	var car2ID int
	if car2IDParam != "" {
		car2ID, err = strconv.Atoi(car2IDParam)
		if err != nil {
			log.Printf("Error converting car2 ID %q to integer: %v", car2IDParam, err)
			h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request",
				fmt.Sprintf("Invalid car ID for car 2: %q is not a valid number", car2IDParam))
			return
		}

		car2, err = h.APIClient.GetCarByID(car2ID)
		if err != nil {
			log.Printf("Error fetching car with ID %d: %v", car2ID, err)
			h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car 2 not found")
			return
		}
	}

	// Process car3
	var car3 models.CarModel
	var car3ID int
	if car3IDParam != "" {
		car3ID, err = strconv.Atoi(car3IDParam)
		if err != nil {
			log.Printf("Error converting car3 ID %q to integer: %v", car3IDParam, err)
			h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request",
				fmt.Sprintf("Invalid car ID for car 3: %q is not a valid number", car3IDParam))
			return
		}

		car3, err = h.APIClient.GetCarByID(car3ID)
		if err != nil {
			log.Printf("Error fetching car with ID %d: %v", car3ID, err)
			h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car 3 not found")
			return
		}
	}

	// Process car4
	var car4 models.CarModel
	var car4ID int
	if car4IDParam != "" {
		car4ID, err = strconv.Atoi(car4IDParam)
		if err != nil {
			log.Printf("Error converting car4 ID %q to integer: %v", car4IDParam, err)
			h.ErrorHandler.HandleError(w, r, StatusBadRequest, "Bad Request",
				fmt.Sprintf("Invalid car ID for car 4: %q is not a valid number", car4IDParam))
			return
		}

		car4, err = h.APIClient.GetCarByID(car4ID)
		if err != nil {
			log.Printf("Error fetching car with ID %d: %v", car4ID, err)
			h.ErrorHandler.HandleError(w, r, StatusNotFound, "Not Found", "Car 4 not found")
			return
		}
	}

	manufacturers, err := h.APIClient.GetManufacturers()
	if err != nil {
		log.Printf("Error fetching manufacturers: %v", err)
		manufacturers = []models.Manufacturer{}
	}

	categories, err := h.APIClient.GetCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		categories = []models.Category{}
	}

	var manufacturer1Name, manufacturer2Name, category1Name, category2Name string
	var manufacturer1Country, manufacturer2Country string
	var manufacturer1FoundingYear, manufacturer2FoundingYear int

	// Add new variables for car3 and car4
	var manufacturer3Name, manufacturer4Name, category3Name, category4Name string
	var manufacturer3Country, manufacturer4Country string
	var manufacturer3FoundingYear, manufacturer4FoundingYear int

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
		if car3IDParam != "" && m.ID == car3.ManufacturerID {
			manufacturer3Name = m.Name
			manufacturer3Country = m.Country
			manufacturer3FoundingYear = m.FoundingYear
		}
		if car4IDParam != "" && m.ID == car4.ManufacturerID {
			manufacturer4Name = m.Name
			manufacturer4Country = m.Country
			manufacturer4FoundingYear = m.FoundingYear
		}
	}

	for _, c := range categories {
		if c.ID == car1.CategoryID {
			category1Name = c.Name
		}
		if c.ID == car2.CategoryID {
			category2Name = c.Name
		}
		if car3IDParam != "" && c.ID == car3.CategoryID {
			category3Name = c.Name
		}
		if car4IDParam != "" && c.ID == car4.CategoryID {
			category4Name = c.Name
		}
	}

	data := struct {
		Car1                         models.CarModel
		Car2                         models.CarModel
		Car3                         models.CarModel
		Car4                         models.CarModel
		Manufacturer1Name            string
		Manufacturer2Name            string
		Manufacturer3Name            string
		Manufacturer4Name            string
		Category1Name                string
		Category2Name                string
		Category3Name                string
		Category4Name                string
		Car1ManufacturerCountry      string
		Car2ManufacturerCountry      string
		Car3ManufacturerCountry      string
		Car4ManufacturerCountry      string
		Car1ManufacturerFoundingYear int
		Car2ManufacturerFoundingYear int
		Car3ManufacturerFoundingYear int
		Car4ManufacturerFoundingYear int
		CurrentYear                  int
	}{
		Car1:                         car1,
		Car2:                         car2,
		Car3:                         car3,
		Car4:                         car4,
		Manufacturer1Name:            manufacturer1Name,
		Manufacturer2Name:            manufacturer2Name,
		Manufacturer3Name:            manufacturer3Name,
		Manufacturer4Name:            manufacturer4Name,
		Category1Name:                category1Name,
		Category2Name:                category2Name,
		Category3Name:                category3Name,
		Category4Name:                category4Name,
		Car1ManufacturerCountry:      manufacturer1Country,
		Car2ManufacturerCountry:      manufacturer2Country,
		Car3ManufacturerCountry:      manufacturer3Country,
		Car4ManufacturerCountry:      manufacturer4Country,
		Car1ManufacturerFoundingYear: manufacturer1FoundingYear,
		Car2ManufacturerFoundingYear: manufacturer2FoundingYear,
		Car3ManufacturerFoundingYear: manufacturer3FoundingYear,
		Car4ManufacturerFoundingYear: manufacturer4FoundingYear,
		CurrentYear:                  time.Now().Year(),
	}

	err = h.TemplateManager.RenderTemplateToResponse(w, "comparison.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

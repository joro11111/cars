/*
Package handlers contains HTTP handlers for the Car Showcase application.
Each handler is responsible for processing HTTP requests, interacting with the
data layer, and rendering appropriate responses.
*/
package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cars-showcase/internal/api"
	"github.com/cars-showcase/internal/models"
	"github.com/cars-showcase/internal/templates"
)

// SessionCookieName is the name of the cookie used to track user sessions
const SessionCookieName = "cars_session_id"

// HomeHandler handles requests for the home page (car listing with filters)
type HomeHandler struct {
	APIClient       *api.Client
	TemplateManager *templates.Manager
}

// NewHomeHandler creates a new home handler
func NewHomeHandler(apiClient *api.Client, tmplManager *templates.Manager) *HomeHandler {
	return &HomeHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
	}
}

// generateSessionID creates a cryptographically secure random session ID
func generateSessionID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		// If we can't generate random bytes, use timestamp as fallback
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}

// getUserID gets or creates a user ID from the session cookie
func getUserID(r *http.Request, w http.ResponseWriter) string {
	// Check for existing session ID in cookies
	cookie, err := r.Cookie(SessionCookieName)
	if err == nil && cookie.Value != "" {
		return cookie.Value
	}

	// Create a new session ID
	sessionID := generateSessionID()

	// Set the session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400 * 30, // 30 days
	})

	return sessionID
}

// ServeHTTP handles HTTP requests for the home page
func (h *HomeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Get user ID from session
	userID := getUserID(r, w)

	// Get filter parameters from query string
	filterParams := make(map[string]string)

	manufacturerID := r.URL.Query().Get("manufacturer")
	if manufacturerID != "" {
		filterParams["manufacturer"] = manufacturerID
	}

	categoryID := r.URL.Query().Get("category")
	if categoryID != "" {
		filterParams["category"] = categoryID
	}

	year := r.URL.Query().Get("year")
	if year != "" {
		filterParams["year"] = year
	}

	search := r.URL.Query().Get("search")
	if search != "" {
		filterParams["search"] = search
	}

	// Save search history if search or filters are provided
	if search != "" || len(filterParams) > 0 {
		err := h.APIClient.SaveSearch(userID, search, filterParams)
		if err != nil {
			log.Printf("Error saving search history: %v", err)
		}
	}

	// Fetch data from API
	cars, err := h.APIClient.GetCars()
	if err != nil {
		log.Printf("Error fetching cars: %v", err)
		http.Error(w, "Failed to fetch cars", http.StatusInternalServerError)
		return
	}

	manufacturers, err := h.APIClient.GetManufacturers()
	if err != nil {
		log.Printf("Error fetching manufacturers: %v", err)
		http.Error(w, "Failed to fetch manufacturers", http.StatusInternalServerError)
		return
	}

	categories, err := h.APIClient.GetCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}

	// Initialize empty recommendations
	var recommendations []models.RecommendationGroup

	// Only get recommendations if there are search or filter parameters
	// This ensures the "previous searches" box won't appear on page load/reload
	if search != "" || (len(filterParams) > 0 && filterParams["search"] != "") {
		recs, err := h.APIClient.GetRecommendations(userID)
		if err != nil {
			log.Printf("Error getting recommendations: %v", err)
			// Continue without recommendations
		} else {
			recommendations = recs
		}
	}

	// Apply filters
	if len(filterParams) > 0 {
		cars = filterCars(cars, filterParams)
	}

	// Prepare data for template
	data := models.PageData{
		Cars:            cars,
		Manufacturers:   manufacturers,
		Categories:      categories,
		FilterParams:    filterParams,
		CurrentYear:     time.Now().Year(),
		Recommendations: recommendations,
	}

	// Render template
	err = h.TemplateManager.RenderTemplateToResponse(w, "home.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

// filterCars filters a list of cars based on filter parameters
func filterCars(cars []models.CarModel, filters map[string]string) []models.CarModel {
	if len(filters) == 0 {
		return cars
	}

	var filtered []models.CarModel

	for _, car := range cars {
		match := true

		// Check manufacturer filter
		if manufacturerID, ok := filters["manufacturer"]; ok {
			id, _ := strconv.Atoi(manufacturerID)
			if car.ManufacturerID != id {
				match = false
			}
		}

		// Check category filter
		if categoryID, ok := filters["category"]; ok {
			id, _ := strconv.Atoi(categoryID)
			if car.CategoryID != id {
				match = false
			}
		}

		// Check year filter
		if year, ok := filters["year"]; ok {
			y, _ := strconv.Atoi(year)
			if car.Year != y {
				match = false
			}
		}

		// Check search filter
		if search, ok := filters["search"]; ok {
			if !strings.Contains(strings.ToLower(car.Name), strings.ToLower(search)) {
				match = false
			}
		}

		if match {
			filtered = append(filtered, car)
		}
	}

	return filtered
}

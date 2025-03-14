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

const SessionCookieName = "cars_session_id"

type HomeHandler struct {
	APIClient       *api.Client
	TemplateManager *templates.Manager
	ErrorHandler    *ErrorHandler
}

func NewHomeHandler(apiClient *api.Client, tmplManager *templates.Manager) *HomeHandler {
	return &HomeHandler{
		APIClient:       apiClient,
		TemplateManager: tmplManager,
		ErrorHandler:    NewErrorHandler(tmplManager),
	}
}

func generateSessionID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}

func getUserID(r *http.Request, w http.ResponseWriter) string {
	cookie, err := r.Cookie(SessionCookieName)
	if err == nil && cookie.Value != "" {
		return cookie.Value
	}

	sessionID := generateSessionID()

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400 * 30,
	})

	return sessionID
}

func (h *HomeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r, w)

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

	// Get advanced filter parameters
	transmission := r.URL.Query().Get("transmission")
	if transmission != "" {
		filterParams["transmission"] = transmission
	}

	drivetrain := r.URL.Query().Get("drivetrain")
	if drivetrain != "" {
		filterParams["drivetrain"] = drivetrain
	}

	engineType := r.URL.Query().Get("engine_type")
	if engineType != "" {
		filterParams["engine_type"] = engineType
	}

	hpMin := r.URL.Query().Get("hp_min")
	if hpMin != "" {
		filterParams["hp_min"] = hpMin
	}

	hpMax := r.URL.Query().Get("hp_max")
	if hpMax != "" {
		filterParams["hp_max"] = hpMax
	}

	if search != "" || len(filterParams) > 0 {
		// Use background processing for analytics
		h.APIClient.BackgroundAnalytics(userID, "search", map[string]string{
			"search":  search,
			"filters": strconv.Itoa(len(filterParams)),
		})

		// Non-blocking search history save
		go func() {
			err := h.APIClient.SaveSearch(userID, search, filterParams)
			if err != nil {
				log.Printf("Error saving search history: %v", err)
			}
		}()
	}

	// Use concurrent data fetching for improved performance
	cars, manufacturers, categories, err := h.APIClient.FetchAllDataConcurrently()
	if err != nil {
		log.Printf("Error fetching data concurrently: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	// Process recommendations concurrently if needed
	recommendationsChan := make(chan []models.RecommendationGroup, 1)

	if search != "" || (len(filterParams) > 0 && filterParams["search"] != "") {
		go func() {
			recs, err := h.APIClient.GetRecommendations(userID)
			if err != nil {
				log.Printf("Error getting recommendations: %v", err)
				recommendationsChan <- []models.RecommendationGroup{}
			} else {
				recommendationsChan <- recs
			}
		}()
	} else {
		// If not needed, send empty recommendations immediately
		recommendationsChan <- []models.RecommendationGroup{}
	}

	// Apply filters if needed
	if len(filterParams) > 0 {
		cars = filterCars(cars, filterParams)
	}

	// Wait for recommendations
	recommendations := <-recommendationsChan

	data := models.PageData{
		Cars:            cars,
		Manufacturers:   manufacturers,
		Categories:      categories,
		FilterParams:    filterParams,
		CurrentYear:     time.Now().Year(),
		Recommendations: recommendations,
	}

	err = h.TemplateManager.RenderTemplateToResponse(w, "home.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}
}

func filterCars(cars []models.CarModel, filters map[string]string) []models.CarModel {
	if len(filters) == 0 {
		return cars
	}

	filtered := []models.CarModel{}

	for _, car := range cars {
		// Check manufacturer filter
		if manufacturerID, exists := filters["manufacturer"]; exists {
			id, err := strconv.Atoi(manufacturerID)
			if err != nil || car.ManufacturerID != id {
				continue
			}
		}

		// Check category filter
		if categoryID, exists := filters["category"]; exists {
			id, err := strconv.Atoi(categoryID)
			if err != nil || car.CategoryID != id {
				continue
			}
		}

		// Check year filter
		if yearStr, exists := filters["year"]; exists {
			year, err := strconv.Atoi(yearStr)
			if err != nil || car.Year != year {
				continue
			}
		}

		// Check search filter
		if search, exists := filters["search"]; exists && search != "" {
			searchLower := strings.ToLower(search)
			nameLower := strings.ToLower(car.Name)
			if !strings.Contains(nameLower, searchLower) {
				continue
			}
		}

		// Check transmission filter
		if transmission, exists := filters["transmission"]; exists && transmission != "" {
			if !strings.Contains(car.Specifications.Transmission, transmission) {
				continue
			}
		}

		// Check drivetrain filter
		if drivetrain, exists := filters["drivetrain"]; exists && drivetrain != "" {
			if car.Specifications.Drivetrain != drivetrain {
				continue
			}
		}

		// Check engine type filter
		if engineType, exists := filters["engine_type"]; exists && engineType != "" {
			if !strings.Contains(car.Specifications.Engine, engineType) {
				continue
			}
		}

		// Check horsepower minimum filter
		if hpMinStr, exists := filters["hp_min"]; exists && hpMinStr != "" {
			hpMin, err := strconv.Atoi(hpMinStr)
			if err == nil && car.Specifications.Horsepower < hpMin {
				continue
			}
		}

		// Check horsepower maximum filter
		if hpMaxStr, exists := filters["hp_max"]; exists && hpMaxStr != "" {
			hpMax, err := strconv.Atoi(hpMaxStr)
			if err == nil && car.Specifications.Horsepower > hpMax {
				continue
			}
		}

		filtered = append(filtered, car)
	}

	return filtered
}

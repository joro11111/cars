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

	if search != "" || len(filterParams) > 0 {
		err := h.APIClient.SaveSearch(userID, search, filterParams)
		if err != nil {
			log.Printf("Error saving search history: %v", err)
		}
	}

	cars, err := h.APIClient.GetCars()
	if err != nil {
		log.Printf("Error fetching cars: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	manufacturers, err := h.APIClient.GetManufacturers()
	if err != nil {
		log.Printf("Error fetching manufacturers: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	categories, err := h.APIClient.GetCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		h.ErrorHandler.Handle500(w, r, err)
		return
	}

	var recommendations []models.RecommendationGroup

	if search != "" || (len(filterParams) > 0 && filterParams["search"] != "") {
		recs, err := h.APIClient.GetRecommendations(userID)
		if err != nil {
			log.Printf("Error getting recommendations: %v", err)
		} else {
			recommendations = recs
		}
	}

	if len(filterParams) > 0 {
		cars = filterCars(cars, filterParams)
	}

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
	filtered := make([]models.CarModel, 0)

	for _, car := range cars {
		matches := true

		if manufacturerID, ok := filters["manufacturer"]; ok {
			if strconv.Itoa(car.ManufacturerID) != manufacturerID {
				matches = false
			}
		}

		if categoryID, ok := filters["category"]; ok {
			if strconv.Itoa(car.CategoryID) != categoryID {
				matches = false
			}
		}

		if year, ok := filters["year"]; ok {
			if strconv.Itoa(car.Year) != year {
				matches = false
			}
		}

		if search, ok := filters["search"]; ok && search != "" {
			if !strings.Contains(strings.ToLower(car.Name), strings.ToLower(search)) {
				matches = false
			}
		}

		if matches {
			filtered = append(filtered, car)
		}
	}

	return filtered
}

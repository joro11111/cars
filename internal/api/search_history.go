/*
Package api handles all interactions with the Car Showcase API.
This file contains functions related to search history and recommendations.
*/
package api

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/cars-showcase/internal/models"
)

// inMemorySearchHistory is a simple in-memory storage for search history
// In a production environment, this would be stored in a database
var inMemorySearchHistory = make(map[string][]models.SearchHistory)

// SaveSearch saves a search query to the user's search history
// Returns an error if saving fails
func (c *Client) SaveSearch(userID string, query string, filters map[string]string) error {
	// Create search history entry
	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return fmt.Errorf("failed to serialize filters: %w", err)
	}

	searchHistory := models.SearchHistory{
		ID:        len(inMemorySearchHistory[userID]) + 1,
		UserID:    userID,
		Query:     query,
		Filters:   string(filtersJSON),
		Timestamp: time.Now(),
	}

	// Add to in-memory storage
	inMemorySearchHistory[userID] = append(inMemorySearchHistory[userID], searchHistory)

	// In a real implementation, we would save to the API/database with:
	// return c.postJSON(fmt.Sprintf("%s/search-history", c.BaseURL), searchHistory)

	return nil
}

// GetSearchHistory retrieves the search history for a user
// Returns the history and any error that occurred
func (c *Client) GetSearchHistory(userID string) ([]models.SearchHistory, error) {
	// Return from in-memory storage
	history, exists := inMemorySearchHistory[userID]
	if !exists {
		return []models.SearchHistory{}, nil
	}
	return history, nil

	// In a real implementation, we would fetch from the API with:
	// var history []models.SearchHistory
	// err := c.fetchJSON(fmt.Sprintf("%s/search-history/%s", c.BaseURL, url.PathEscape(userID)), &history)
	// return history, err
}

// GetRecommendations generates recommendations based on a user's search history
// Returns recommendations and any error that occurred
func (c *Client) GetRecommendations(userID string) ([]models.RecommendationGroup, error) {
	history, err := c.GetSearchHistory(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get search history: %w", err)
	}

	if len(history) == 0 {
		return []models.RecommendationGroup{}, nil
	}

	// Get all cars
	cars, err := c.GetCars()
	if err != nil {
		return nil, fmt.Errorf("failed to get cars: %w", err)
	}

	recommendations := []models.RecommendationGroup{}

	// Create recommendations based on search terms
	searchTerms := make(map[string]int)
	for _, search := range history {
		if search.Query != "" {
			searchTerms[strings.ToLower(search.Query)]++
		}
	}

	if len(searchTerms) > 0 {
		// Find matching cars based on search terms
		carMatches := []models.SearchRecommendation{}
		for _, car := range cars {
			for term, count := range searchTerms {
				if strings.Contains(strings.ToLower(car.Name), term) {
					relevance := float64(count) / float64(len(history))
					carMatches = append(carMatches, models.SearchRecommendation{
						CarID:       car.ID,
						Reason:      fmt.Sprintf("Based on your search for '%s'", term),
						Relevance:   relevance,
						DisplayText: car.Name,
					})
					break
				}
			}

			// Limit to top 5 recommendations
			if len(carMatches) >= 5 {
				break
			}
		}

		if len(carMatches) > 0 {
			recommendations = append(recommendations, models.RecommendationGroup{
				Title:           "Based on your previous searches",
				Recommendations: carMatches,
			})
		}
	}

	// Create recommendations based on filters
	manufacturerFilters := make(map[int]int)
	categoryFilters := make(map[int]int)
	yearFilters := make(map[int]int)

	for _, search := range history {
		if search.Filters == "" {
			continue
		}

		var filters map[string]string
		if err := json.Unmarshal([]byte(search.Filters), &filters); err != nil {
			log.Printf("Error parsing filters: %v", err)
			continue
		}

		if manufacturerID, ok := filters["manufacturer"]; ok {
			id := 0
			fmt.Sscanf(manufacturerID, "%d", &id)
			if id > 0 {
				manufacturerFilters[id]++
			}
		}

		if categoryID, ok := filters["category"]; ok {
			id := 0
			fmt.Sscanf(categoryID, "%d", &id)
			if id > 0 {
				categoryFilters[id]++
			}
		}

		if yearStr, ok := filters["year"]; ok {
			year := 0
			fmt.Sscanf(yearStr, "%d", &year)
			if year > 0 {
				yearFilters[year]++
			}
		}
	}

	// Find similar cars based on filters
	if len(manufacturerFilters) > 0 || len(categoryFilters) > 0 || len(yearFilters) > 0 {
		filterMatches := []models.SearchRecommendation{}

		for _, car := range cars {
			score := 0
			reason := "Similar to your previous interests"

			if count, exists := manufacturerFilters[car.ManufacturerID]; exists {
				score += count
			}

			if count, exists := categoryFilters[car.CategoryID]; exists {
				score += count
			}

			if count, exists := yearFilters[car.Year]; exists {
				score += count
			}

			if score > 0 {
				relevance := float64(score) / float64(len(history))
				filterMatches = append(filterMatches, models.SearchRecommendation{
					CarID:       car.ID,
					Reason:      reason,
					Relevance:   relevance,
					DisplayText: car.Name,
				})
			}

			// Limit to top 5 recommendations
			if len(filterMatches) >= 5 {
				break
			}
		}

		if len(filterMatches) > 0 {
			recommendations = append(recommendations, models.RecommendationGroup{
				Title:           "You might also like",
				Recommendations: filterMatches,
			})
		}
	}

	return recommendations, nil
}

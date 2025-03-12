/*
Package api handles all interactions with the Car Showcase API.
This file contains functions related to search history and recommendations.
*/
package api

import (
	"encoding/json"
	"fmt"
	"sort"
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

		// Get top search terms (up to 3)
		type searchTermCount struct {
			Term  string
			Count int
		}
		var topTerms []searchTermCount
		for term, count := range searchTerms {
			topTerms = append(topTerms, searchTermCount{term, count})
		}

		// Sort by count descending
		sort.Slice(topTerms, func(i, j int) bool {
			return topTerms[i].Count > topTerms[j].Count
		})

		// Limit to top 3 terms
		if len(topTerms) > 3 {
			topTerms = topTerms[:3]
		}

		// Create a personalized title based on search history
		title := "Based on your previous searches"

		for _, car := range cars {
			for term, count := range searchTerms {
				if strings.Contains(strings.ToLower(car.Name), term) {
					relevance := float64(count) / float64(len(history))
					carMatches = append(carMatches, models.SearchRecommendation{
						CarID:       car.ID,
						Reason:      fmt.Sprintf("Matches your search for '%s'", term),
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
				Title:           title,
				Recommendations: carMatches,
			})
		}
	}

	// Removed: The "You might also like" section based on filters
	// was previously here - this has been removed per user request

	return recommendations, nil
}

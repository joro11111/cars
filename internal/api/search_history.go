package api

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/cars-showcase/internal/models"
)

var inMemorySearchHistory = make(map[string][]models.SearchHistory)

func (c *Client) SaveSearch(userID string, query string, filters map[string]string) error {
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

	inMemorySearchHistory[userID] = append(inMemorySearchHistory[userID], searchHistory)

	return nil
}

func (c *Client) GetSearchHistory(userID string) ([]models.SearchHistory, error) {
	history, exists := inMemorySearchHistory[userID]
	if !exists {
		return []models.SearchHistory{}, nil
	}
	return history, nil
}

func (c *Client) GetRecommendations(userID string) ([]models.RecommendationGroup, error) {
	history, err := c.GetSearchHistory(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get search history: %w", err)
	}

	if len(history) == 0 {
		return []models.RecommendationGroup{}, nil
	}

	// Collect and count search terms
	searchTerms := make(map[string]int)
	for _, search := range history {
		if search.Query != "" {
			searchTerms[strings.ToLower(search.Query)]++
		}
	}

	if len(searchTerms) == 0 {
		return []models.RecommendationGroup{}, nil
	}

	// Sort search terms by frequency
	type searchTermCount struct {
		Term  string
		Count int
	}
	var topTerms []searchTermCount
	for term, count := range searchTerms {
		topTerms = append(topTerms, searchTermCount{term, count})
	}

	sort.Slice(topTerms, func(i, j int) bool {
		return topTerms[i].Count > topTerms[j].Count
	})

	// Limit to top 3 search terms
	if len(topTerms) > 3 {
		topTerms = topTerms[:3]
	}

	// Fetch cars only after we've determined we need them
	cars, err := c.GetCars()
	if err != nil {
		return nil, fmt.Errorf("failed to get cars: %w", err)
	}

	carMatches := []models.SearchRecommendation{}
	title := "Based on your previous searches"

	// Process each car once
	for _, car := range cars {
		carName := strings.ToLower(car.Name)

		// Check against all top terms
		for _, termInfo := range topTerms {
			if strings.Contains(carName, termInfo.Term) {
				relevance := float64(termInfo.Count) / float64(len(history))
				carMatches = append(carMatches, models.SearchRecommendation{
					CarID:       car.ID,
					Reason:      fmt.Sprintf("Matches your search for '%s'", termInfo.Term),
					Relevance:   relevance,
					DisplayText: car.Name,
				})
				break // Only match a car once
			}
		}

		if len(carMatches) >= 5 {
			break // Limit to 5 recommendations
		}
	}

	if len(carMatches) == 0 {
		return []models.RecommendationGroup{}, nil
	}

	return []models.RecommendationGroup{
		{
			Title:           title,
			Recommendations: carMatches,
		},
	}, nil
}

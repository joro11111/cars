package api

import (
	"log"
	"time"

	"github.com/cars-showcase/internal/models"
)

// Result is a generic container for API results
type Result struct {
	Value interface{}
	Err   error
}

// FetchAllDataConcurrently fetches cars, manufacturers, and categories concurrently
// using Go routines and channels for better performance
//
// Returns:
// - []models.CarModel: A slice of car models
// - []models.Manufacturer: A slice of manufacturers
// - []models.Category: A slice of categories
// - error: Any error encountered during the requests
func (c *Client) FetchAllDataConcurrently() ([]models.CarModel, []models.Manufacturer, []models.Category, error) {
	// Use the cached version for better performance
	return c.Cache.FetchAllDataConcurrentlyCached(c)
}

// FetchCarDetailsAsync fetches car details along with manufacturer and category information
// concurrently using Go routines and channels
//
// Parameters:
// - id: The car ID to fetch
//
// Returns:
// - models.CarModel: The requested car
// - models.Manufacturer: The car's manufacturer
// - models.Category: The car's category
// - error: Any error encountered during the requests
func (c *Client) FetchCarDetailsAsync(id int) (models.CarModel, models.Manufacturer, models.Category, error) {
	// Use the cached version for better performance
	return c.Cache.FetchCarDetailsAsyncCached(c, id)
}

// BackgroundAnalytics handles logging and analytics in a background goroutine
// so it doesn't block the main request flow
//
// Parameters:
// - userID: The user's ID
// - action: The action being performed
// - metadata: Any additional metadata to log
func (c *Client) BackgroundAnalytics(userID, action string, metadata map[string]string) {
	// Use the analytics module to process events asynchronously
	LogAnalyticsEvent(userID, action, metadata)

	// Also log to standard output for immediate visibility
	go func() {
		// Don't block the main flow with analytics processing
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Recovered from analytics processing error: %v", r)
			}
		}()

		log.Printf("User %s performed %s at %s",
			userID,
			action,
			time.Now().Format(time.RFC3339))
	}()
}

package api

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/cars-showcase/internal/models"
)

// APICache represents a cache for API responses
type APICache struct {
	cars            []models.CarModel
	manufacturers   []models.Manufacturer
	categories      []models.Category
	carDetails      map[int]models.CarModel
	manufacturerMap map[int]models.Manufacturer
	categoryMap     map[int]models.Category

	lastFetchTime map[string]time.Time
	cacheTTL      time.Duration
	mutex         sync.RWMutex
}

// NewAPICache creates a new API cache with the given TTL (time to live)
func NewAPICache(ttl time.Duration) *APICache {
	return &APICache{
		carDetails:      make(map[int]models.CarModel),
		manufacturerMap: make(map[int]models.Manufacturer),
		categoryMap:     make(map[int]models.Category),
		lastFetchTime:   make(map[string]time.Time),
		cacheTTL:        ttl,
	}
}

// shouldRefresh checks if the cache for a particular resource should be refreshed
func (c *APICache) shouldRefresh(resource string) bool {
	c.mutex.RLock()
	lastFetch, exists := c.lastFetchTime[resource]
	c.mutex.RUnlock()

	return !exists || time.Since(lastFetch) > c.cacheTTL
}

// updateLastFetchTime updates the last fetch time for a resource
func (c *APICache) updateLastFetchTime(resource string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.lastFetchTime[resource] = time.Now()
}

// GetCachedCars returns cached cars or fetches them if needed
func (c *APICache) GetCachedCars(client *Client) ([]models.CarModel, error) {
	c.mutex.RLock()
	if len(c.cars) > 0 && !c.shouldRefresh("cars") {
		cars := c.cars
		c.mutex.RUnlock()
		return cars, nil
	}
	c.mutex.RUnlock()

	// Cache miss or expired, fetch new data
	cars, err := client.GetCars()
	if err != nil {
		return nil, err
	}

	// Update cache
	c.mutex.Lock()
	c.cars = cars
	c.mutex.Unlock()

	c.updateLastFetchTime("cars")
	log.Printf("API Cache: Updated cars cache with %d entries", len(cars))

	return cars, nil
}

// GetCachedManufacturers returns cached manufacturers or fetches them if needed
func (c *APICache) GetCachedManufacturers(client *Client) ([]models.Manufacturer, error) {
	c.mutex.RLock()
	if len(c.manufacturers) > 0 && !c.shouldRefresh("manufacturers") {
		manufacturers := c.manufacturers
		c.mutex.RUnlock()
		return manufacturers, nil
	}
	c.mutex.RUnlock()

	// Cache miss or expired, fetch new data
	manufacturers, err := client.GetManufacturers()
	if err != nil {
		return nil, err
	}

	// Update cache
	c.mutex.Lock()
	c.manufacturers = manufacturers

	// Also update manufacturer map for faster lookups
	for _, m := range manufacturers {
		c.manufacturerMap[m.ID] = m
	}
	c.mutex.Unlock()

	c.updateLastFetchTime("manufacturers")
	log.Printf("API Cache: Updated manufacturers cache with %d entries", len(manufacturers))

	return manufacturers, nil
}

// GetCachedCategories returns cached categories or fetches them if needed
func (c *APICache) GetCachedCategories(client *Client) ([]models.Category, error) {
	c.mutex.RLock()
	if len(c.categories) > 0 && !c.shouldRefresh("categories") {
		categories := c.categories
		c.mutex.RUnlock()
		return categories, nil
	}
	c.mutex.RUnlock()

	// Cache miss or expired, fetch new data
	categories, err := client.GetCategories()
	if err != nil {
		return nil, err
	}

	// Update cache
	c.mutex.Lock()
	c.categories = categories

	// Also update category map for faster lookups
	for _, cat := range categories {
		c.categoryMap[cat.ID] = cat
	}
	c.mutex.Unlock()

	c.updateLastFetchTime("categories")
	log.Printf("API Cache: Updated categories cache with %d entries", len(categories))

	return categories, nil
}

// GetCachedCarByID returns a cached car or fetches it if needed
func (c *APICache) GetCachedCarByID(client *Client, id int) (models.CarModel, error) {
	c.mutex.RLock()
	car, exists := c.carDetails[id]
	if exists && !c.shouldRefresh(fmt.Sprintf("car_%d", id)) {
		c.mutex.RUnlock()
		return car, nil
	}
	c.mutex.RUnlock()

	// Cache miss or expired, fetch new data
	car, err := client.GetCarByID(id)
	if err != nil {
		return models.CarModel{}, err
	}

	// Update cache
	c.mutex.Lock()
	c.carDetails[id] = car
	c.mutex.Unlock()

	c.updateLastFetchTime(fmt.Sprintf("car_%d", id))
	log.Printf("API Cache: Updated cache for car ID %d", id)

	return car, nil
}

// GetCachedManufacturer returns a cached manufacturer or fetches it if needed
func (c *APICache) GetCachedManufacturer(client *Client, id int) (models.Manufacturer, error) {
	// First, check if we have the manufacturer in our map
	c.mutex.RLock()
	manufacturer, exists := c.manufacturerMap[id]
	if exists && !c.shouldRefresh(fmt.Sprintf("manufacturer_%d", id)) {
		c.mutex.RUnlock()
		return manufacturer, nil
	}
	c.mutex.RUnlock()

	// If not in cache, check if we have all manufacturers cached
	if !c.shouldRefresh("manufacturers") {
		// Try to populate the complete manufacturers list
		_, err := c.GetCachedManufacturers(client)
		if err == nil {
			// Check if the ID is now in the cache
			c.mutex.RLock()
			manufacturer, exists := c.manufacturerMap[id]
			c.mutex.RUnlock()

			if exists {
				return manufacturer, nil
			}
		}
	}

	// If still not found, fetch individually
	manufacturer, err := client.GetManufacturer(id)
	if err != nil {
		return models.Manufacturer{}, err
	}

	// Update cache
	c.mutex.Lock()
	c.manufacturerMap[id] = manufacturer
	c.mutex.Unlock()

	c.updateLastFetchTime(fmt.Sprintf("manufacturer_%d", id))
	log.Printf("API Cache: Updated cache for manufacturer ID %d", id)

	return manufacturer, nil
}

// GetCachedCategory returns a cached category or fetches it if needed
func (c *APICache) GetCachedCategory(client *Client, id int) (models.Category, error) {
	// First, check if we have the category in our map
	c.mutex.RLock()
	category, exists := c.categoryMap[id]
	if exists && !c.shouldRefresh(fmt.Sprintf("category_%d", id)) {
		c.mutex.RUnlock()
		return category, nil
	}
	c.mutex.RUnlock()

	// If not in cache, check if we have all categories cached
	if !c.shouldRefresh("categories") {
		// Try to populate the complete categories list
		_, err := c.GetCachedCategories(client)
		if err == nil {
			// Check if the ID is now in the cache
			c.mutex.RLock()
			category, exists := c.categoryMap[id]
			c.mutex.RUnlock()

			if exists {
				return category, nil
			}
		}
	}

	// If still not found, fetch individually
	category, err := client.GetCategory(id)
	if err != nil {
		return models.Category{}, err
	}

	// Update cache
	c.mutex.Lock()
	c.categoryMap[id] = category
	c.mutex.Unlock()

	c.updateLastFetchTime(fmt.Sprintf("category_%d", id))
	log.Printf("API Cache: Updated cache for category ID %d", id)

	return category, nil
}

// FetchAllDataConcurrentlyCached fetches and caches all data concurrently
func (c *APICache) FetchAllDataConcurrentlyCached(client *Client) ([]models.CarModel, []models.Manufacturer, []models.Category, error) {
	// Check if we need to refresh any cache
	refreshCars := c.shouldRefresh("cars")
	refreshManufacturers := c.shouldRefresh("manufacturers")
	refreshCategories := c.shouldRefresh("categories")

	// If all caches are fresh, return cached data
	if !refreshCars && !refreshManufacturers && !refreshCategories {
		c.mutex.RLock()
		cars := c.cars
		manufacturers := c.manufacturers
		categories := c.categories
		c.mutex.RUnlock()

		return cars, manufacturers, categories, nil
	}

	// Otherwise, fetch only what needs refreshing
	var cars []models.CarModel
	var manufacturers []models.Manufacturer
	var categories []models.Category
	var carsErr, manufacturersErr, categoriesErr error

	var wg sync.WaitGroup

	if refreshCars {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cars, carsErr = c.GetCachedCars(client)
		}()
	} else {
		c.mutex.RLock()
		cars = c.cars
		c.mutex.RUnlock()
	}

	if refreshManufacturers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			manufacturers, manufacturersErr = c.GetCachedManufacturers(client)
		}()
	} else {
		c.mutex.RLock()
		manufacturers = c.manufacturers
		c.mutex.RUnlock()
	}

	if refreshCategories {
		wg.Add(1)
		go func() {
			defer wg.Done()
			categories, categoriesErr = c.GetCachedCategories(client)
		}()
	} else {
		c.mutex.RLock()
		categories = c.categories
		c.mutex.RUnlock()
	}

	wg.Wait()

	// Check for errors
	if carsErr != nil {
		return nil, nil, nil, fmt.Errorf("error fetching cars: %w", carsErr)
	}
	if manufacturersErr != nil {
		return nil, nil, nil, fmt.Errorf("error fetching manufacturers: %w", manufacturersErr)
	}
	if categoriesErr != nil {
		return nil, nil, nil, fmt.Errorf("error fetching categories: %w", categoriesErr)
	}

	return cars, manufacturers, categories, nil
}

// FetchCarDetailsAsyncCached fetches car details, manufacturer, and category with caching
func (c *APICache) FetchCarDetailsAsyncCached(client *Client, id int) (models.CarModel, models.Manufacturer, models.Category, error) {
	var car models.CarModel
	var manufacturer models.Manufacturer
	var category models.Category
	var carErr, manufacturerErr, categoryErr error

	// Use WaitGroup to wait for all goroutines to complete
	var wg sync.WaitGroup
	wg.Add(1)

	// Fetch car first
	go func() {
		defer wg.Done()
		car, carErr = c.GetCachedCarByID(client, id)

		if carErr == nil {
			// After getting car, fetch manufacturer and category concurrently
			var wg2 sync.WaitGroup
			wg2.Add(2)

			go func() {
				defer wg2.Done()
				manufacturer, manufacturerErr = c.GetCachedManufacturer(client, car.ManufacturerID)
			}()

			go func() {
				defer wg2.Done()
				category, categoryErr = c.GetCachedCategory(client, car.CategoryID)
			}()

			wg2.Wait()
		}
	}()

	wg.Wait()

	// Check for errors
	if carErr != nil {
		return car, manufacturer, category, fmt.Errorf("error fetching car: %w", carErr)
	}
	if manufacturerErr != nil {
		return car, manufacturer, category, fmt.Errorf("error fetching manufacturer: %w", manufacturerErr)
	}
	if categoryErr != nil {
		return car, manufacturer, category, fmt.Errorf("error fetching category: %w", categoryErr)
	}

	return car, manufacturer, category, nil
}

// ClearCache clears all cached data
func (c *APICache) ClearCache() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.cars = nil
	c.manufacturers = nil
	c.categories = nil
	c.carDetails = make(map[int]models.CarModel)
	c.manufacturerMap = make(map[int]models.Manufacturer)
	c.categoryMap = make(map[int]models.Category)
	c.lastFetchTime = make(map[string]time.Time)

	log.Println("API Cache: Cache cleared")
}

// Global API cache instance
var apiCache *APICache

// InitAPICache initializes the global API cache
func InitAPICache(ttl time.Duration) {
	apiCache = NewAPICache(ttl)
}

// GetAPICache returns the global API cache
func GetAPICache() *APICache {
	if apiCache == nil {
		InitAPICache(5 * time.Minute) // Default TTL
	}
	return apiCache
}

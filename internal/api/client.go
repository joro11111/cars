package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/cars-showcase/internal/models"
)

// Constants for API configuration
const (
	BaseURL    = "http://localhost:3000/api" // Base URL for the API server
	APITimeout = 10                          // API request timeout in seconds
)

// Client is the API client for communicating with the car data API
// It handles all HTTP communication with the API server and provides
// methods for fetching different types of data
type Client struct {
	BaseURL    string       // Base URL of the API server
	HTTPClient *http.Client // HTTP client with timeout
	Cache      *APICache    // Cache for API responses
}

// NewClient creates a new API client with default settings
// Returns:
// - *Client: A new API client ready to make requests
func NewClient() *Client {
	// Initialize the API cache if it doesn't exist
	if apiCache == nil {
		InitAPICache(5 * time.Minute)
	}

	return &Client{
		BaseURL: BaseURL,
		HTTPClient: &http.Client{
			Timeout: time.Duration(APITimeout) * time.Second,
		},
		Cache: apiCache,
	}
}

// IsAPIServerRunning checks if the API server is already running
// by making a test request to the API base URL
// Returns:
// - bool: true if the API server is running, false otherwise
func IsAPIServerRunning() bool {
	client := NewClient()
	resp, err := client.HTTPClient.Get(BaseURL)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// StartAPIServer attempts to start the API server if it's not already running
// It looks for the API server code in multiple locations, then runs the server using Node.js
// Returns:
// - *exec.Cmd: The command used to start the API server, or nil if already running
// - error: Any error encountered while starting the server
func StartAPIServer() (*exec.Cmd, error) {
	if IsAPIServerRunning() {
		log.Println("API server is already running")
		return nil, nil
	}

	log.Println("Starting API server...")

	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current working directory: %w", err)
	}

	apiDirs := []string{
		filepath.Join(cwd, "api"),
		filepath.Join(cwd, "../../api"),
		filepath.Join(cwd, "../api"),
	}

	var apiDir string
	var mainJsPath string

	for _, dir := range apiDirs {
		jsPath := filepath.Join(dir, "main.js")
		if _, err := os.Stat(jsPath); err == nil {
			log.Printf("Found API main.js at: %s", jsPath)
			apiDir = dir
			mainJsPath = jsPath
			break
		}
	}

	if apiDir == "" {
		return nil, fmt.Errorf("could not find API directory with main.js, tried: %v", apiDirs)
	}

	cmd := exec.Command("node", mainJsPath)
	cmd.Dir = apiDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Start()
	if err != nil {
		return nil, fmt.Errorf("failed to start API server: %w", err)
	}

	time.Sleep(2 * time.Second)

	client := NewClient()
	_, err = client.GetCars()
	if err != nil {
		log.Println("API not responding, waiting longer...")
		time.Sleep(3 * time.Second)
		_, err = client.GetCars()
		if err != nil {
			return cmd, fmt.Errorf("API server started but not responding: %w", err)
		}
	}

	log.Println("API server started successfully")
	return cmd, nil
}

// fetchJSON makes an HTTP GET request to the specified URL and unmarshals the JSON response
// into the provided target interface
//
// Parameters:
// - url: The URL to make the request to
// - target: A pointer to the struct where the response will be unmarshaled
//
// Returns:
// - error: Any error encountered during the request or unmarshaling
func (c *Client) fetchJSON(url string, target interface{}) error {
	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned non-200 status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read API response: %w", err)
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("failed to parse API response: %w", err)
	}

	return nil
}

// GetCars fetches all car models from the API
// Returns:
// - []models.CarModel: A slice of car models
// - error: Any error encountered during the request
func (c *Client) GetCars() ([]models.CarModel, error) {
	var cars []models.CarModel
	err := c.fetchJSON(fmt.Sprintf("%s/models", c.BaseURL), &cars)
	if err != nil {
		log.Printf("Error fetching cars from API: %v", err)
		return nil, fmt.Errorf("failed to fetch cars: %w", err)
	}
	return cars, nil
}

// GetManufacturers fetches all manufacturers from the API
// Returns:
// - []models.Manufacturer: A slice of manufacturers
// - error: Any error encountered during the request
func (c *Client) GetManufacturers() ([]models.Manufacturer, error) {
	var manufacturers []models.Manufacturer
	err := c.fetchJSON(fmt.Sprintf("%s/manufacturers", c.BaseURL), &manufacturers)
	return manufacturers, err
}

// GetCategories fetches all car categories from the API
// Returns:
// - []models.Category: A slice of categories
// - error: Any error encountered during the request
func (c *Client) GetCategories() ([]models.Category, error) {
	var categories []models.Category
	err := c.fetchJSON(fmt.Sprintf("%s/categories", c.BaseURL), &categories)
	return categories, err
}

// GetCarByID fetches a specific car model by its ID
// Parameters:
// - id: The unique identifier of the car to fetch
//
// Returns:
// - models.CarModel: The requested car model
// - error: Any error encountered during the request
func (c *Client) GetCarByID(id int) (models.CarModel, error) {
	var car models.CarModel
	err := c.fetchJSON(fmt.Sprintf("%s/models/%d", c.BaseURL, id), &car)
	return car, err
}

// GetManufacturer fetches a specific manufacturer by its ID
// Parameters:
// - id: The unique identifier of the manufacturer to fetch
//
// Returns:
// - models.Manufacturer: The requested manufacturer
// - error: Any error encountered during the request
func (c *Client) GetManufacturer(id int) (models.Manufacturer, error) {
	var manufacturer models.Manufacturer
	err := c.fetchJSON(fmt.Sprintf("%s/manufacturers/%d", c.BaseURL, id), &manufacturer)
	return manufacturer, err
}

// GetCategory fetches a specific category by its ID
// Parameters:
// - id: The unique identifier of the category to fetch
//
// Returns:
// - models.Category: The requested category
// - error: Any error encountered during the request
func (c *Client) GetCategory(id int) (models.Category, error) {
	var category models.Category
	err := c.fetchJSON(fmt.Sprintf("%s/categories/%d", c.BaseURL, id), &category)
	return category, err
}

// GetCarsWithCache fetches cars with caching
func (c *Client) GetCarsWithCache() ([]models.CarModel, error) {
	return c.Cache.GetCachedCars(c)
}

// GetManufacturersWithCache fetches manufacturers with caching
func (c *Client) GetManufacturersWithCache() ([]models.Manufacturer, error) {
	return c.Cache.GetCachedManufacturers(c)
}

// GetCategoriesWithCache fetches categories with caching
func (c *Client) GetCategoriesWithCache() ([]models.Category, error) {
	return c.Cache.GetCachedCategories(c)
}

// GetCarByIDWithCache fetches a specific car with caching
func (c *Client) GetCarByIDWithCache(id int) (models.CarModel, error) {
	return c.Cache.GetCachedCarByID(c, id)
}

// GetManufacturerWithCache fetches a specific manufacturer with caching
func (c *Client) GetManufacturerWithCache(id int) (models.Manufacturer, error) {
	return c.Cache.GetCachedManufacturer(c, id)
}

// GetCategoryWithCache fetches a specific category with caching
func (c *Client) GetCategoryWithCache(id int) (models.Category, error) {
	return c.Cache.GetCachedCategory(c, id)
}

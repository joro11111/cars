/*
Package api handles all interactions with the Car Showcase API.
It provides a client for fetching data from the API and handles
starting the API server if needed.
*/
package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"time"

	"github.com/cars-showcase/internal/models"
)

// Constants for API configuration
const (
	// BaseURL is the base URL for the API server
	BaseURL = "http://localhost:3000/api"

	// Timeout for API requests in seconds
	APITimeout = 10
)

// Client represents an API client for the car showcase API
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new API client with default settings
func NewClient() *Client {
	return &Client{
		BaseURL: BaseURL,
		HTTPClient: &http.Client{
			Timeout: time.Duration(APITimeout) * time.Second,
		},
	}
}

// StartAPIServer attempts to start the API server using npm
// Returns a command handle and error if any
func StartAPIServer() (*exec.Cmd, error) {
	log.Println("Starting API server...")

	cmd := exec.Command("npm", "start")
	cmd.Dir = "./api" // Set working directory to the API folder

	err := cmd.Start()
	if err != nil {
		return nil, fmt.Errorf("failed to start API server: %w", err)
	}

	// Wait a moment for the API server to start
	time.Sleep(2 * time.Second)

	// Check if API is responsive
	client := NewClient()
	_, err = client.GetCars()
	if err != nil {
		// Try one more time after a longer delay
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

// fetchJSON fetches JSON data from a URL and decodes it into the target struct
// target should be a pointer to a struct that matches the JSON structure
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
func (c *Client) GetCars() ([]models.CarModel, error) {
	var cars []models.CarModel
	err := c.fetchJSON(fmt.Sprintf("%s/cars", c.BaseURL), &cars)
	return cars, err
}

// GetManufacturers fetches all manufacturers from the API
func (c *Client) GetManufacturers() ([]models.Manufacturer, error) {
	var manufacturers []models.Manufacturer
	err := c.fetchJSON(fmt.Sprintf("%s/manufacturers", c.BaseURL), &manufacturers)
	return manufacturers, err
}

// GetCategories fetches all car categories from the API
func (c *Client) GetCategories() ([]models.Category, error) {
	var categories []models.Category
	err := c.fetchJSON(fmt.Sprintf("%s/categories", c.BaseURL), &categories)
	return categories, err
}

// GetCarByID fetches a specific car model by its ID
func (c *Client) GetCarByID(id int) (models.CarModel, error) {
	var car models.CarModel
	err := c.fetchJSON(fmt.Sprintf("%s/cars/%d", c.BaseURL, id), &car)
	return car, err
}

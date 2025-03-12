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
	"os"
	"os/exec"
	"path/filepath"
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

// IsAPIServerRunning checks if the API server is already running
func IsAPIServerRunning() bool {
	client := NewClient()
	resp, err := client.HTTPClient.Get(BaseURL)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// StartAPIServer attempts to start the API server using node directly
// Returns a command handle and error if any
func StartAPIServer() (*exec.Cmd, error) {
	// Check if the API server is already running
	if IsAPIServerRunning() {
		log.Println("API server is already running")
		return nil, nil
	}

	log.Println("Starting API server...")

	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current working directory: %w", err)
	}

	// Try to find the API directory in several possible locations
	apiDirs := []string{
		filepath.Join(cwd, "api"),       // Current directory
		filepath.Join(cwd, "../../api"), // Relative to cmd/server
		filepath.Join(cwd, "../api"),    // One level up
	}

	var apiDir string
	var mainJsPath string
	for _, dir := range apiDirs {
		// Check if the directory exists and contains main.js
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

	// Use direct node command with absolute path
	cmd := exec.Command("node", mainJsPath)
	cmd.Dir = apiDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Start()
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
	err := c.fetchJSON(fmt.Sprintf("%s/models", c.BaseURL), &cars)
	if err != nil {
		log.Printf("Error fetching cars from API: %v", err)
		log.Printf("URL: %s/models", c.BaseURL)
		// Retry with a direct request
		resp, err := http.Get(fmt.Sprintf("%s/models", c.BaseURL))
		if err != nil {
			return nil, fmt.Errorf("failed to fetch cars after retry: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("API returned non-200 status code: %d", resp.StatusCode)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read API response: %w", err)
		}

		if err := json.Unmarshal(body, &cars); err != nil {
			return nil, fmt.Errorf("failed to parse API response: %w", err)
		}
	}
	return cars, nil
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
	err := c.fetchJSON(fmt.Sprintf("%s/models/%d", c.BaseURL, id), &car)
	return car, err
}

// GetManufacturer fetches manufacturer details by ID
func (c *Client) GetManufacturer(id int) (models.Manufacturer, error) {
	var manufacturer models.Manufacturer
	err := c.fetchJSON(fmt.Sprintf("%s/manufacturers/%d", c.BaseURL, id), &manufacturer)
	return manufacturer, err
}

// GetCategory fetches category details by ID
func (c *Client) GetCategory(id int) (models.Category, error) {
	var category models.Category
	err := c.fetchJSON(fmt.Sprintf("%s/categories/%d", c.BaseURL, id), &category)
	return category, err
}

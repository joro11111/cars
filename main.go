/*
Car Showcase Application
========================
A web application for browsing, comparing, and exploring various car models.
This application provides a user-friendly interface to view car details,
compare different models, and filter cars based on various criteria.

The application serves as the frontend for a car database, connecting to an API
for data retrieval while providing templated views for user interaction.
*/
package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5" // HTTP router for building Go HTTP services
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors" // CORS middleware for handling cross-origin requests
)

// Constants for application configuration
const (
	APIBaseURL        = "http://localhost:3000/api" // Base URL for the API server
	DefaultServerPort = "8080"                      // Default port for the web server
)

// Data models that match the API response structures

// Manufacturer represents a car manufacturer with its details
type Manufacturer struct {
	ID           int    `json:"id"`           // Unique identifier
	Name         string `json:"name"`         // Manufacturer name
	Country      string `json:"country"`      // Country of origin
	FoundingYear int    `json:"foundingYear"` // Year when the manufacturer was founded
}

// Category represents a car category/type
type Category struct {
	ID   int    `json:"id"`   // Unique identifier
	Name string `json:"name"` // Category name (e.g., SUV, Sedan, etc.)
}

// Specifications contains technical details of a car model
type Specifications struct {
	Engine       string `json:"engine"`       // Engine details (e.g., V6, 2.0L, etc.)
	Horsepower   int    `json:"horsepower"`   // Engine power in HP
	Transmission string `json:"transmission"` // Transmission type (e.g., Automatic, Manual)
	Drivetrain   string `json:"drivetrain"`   // Drivetrain type (e.g., FWD, RWD, AWD)
}

// CarModel represents a car model with all its details
type CarModel struct {
	ID             int            `json:"id"`             // Unique identifier
	Name           string         `json:"name"`           // Model name
	ManufacturerID int            `json:"manufacturerId"` // Reference to the manufacturer
	CategoryID     int            `json:"categoryId"`     // Reference to the category
	Year           int            `json:"year"`           // Model year
	Specifications Specifications `json:"specifications"` // Technical specifications
	Image          string         `json:"image"`          // URL or path to the car image
}

// PageData holds all the data needed for rendering HTML templates
type PageData struct {
	Cars          []CarModel        // List of car models
	Manufacturers []Manufacturer    // List of manufacturers
	Categories    []Category        // List of categories
	Error         string            // Error message, if any
	FilterParams  map[string]string // Parameters used for filtering cars
}

// Helper function to start the API server
func startAPIServer() (*exec.Cmd, error) {
	apiDir := "./api"

	// Check if the API directory exists
	_, err := os.Stat(apiDir)
	if os.IsNotExist(err) {
		// Try the absolute path if the relative path doesn't exist
		workingDir, _ := os.Getwd()
		parts := strings.Split(workingDir, string(os.PathSeparator))

		// Find the "cars" directory in the path
		for i := len(parts) - 1; i >= 0; i-- {
			if parts[i] == "cars" {
				apiDir = filepath.Join(strings.Join(parts[:i+1], string(os.PathSeparator)), "cars", "api")
				break
			}
		}
	}

	// Create the command to start the API server
	cmd := exec.Command("node", "main.js")
	cmd.Dir = apiDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Start the API server
	err = cmd.Start()
	if err != nil {
		return nil, fmt.Errorf("failed to start API server: %v", err)
	}

	// Wait for API server to be ready
	maxAttempts := 10
	for i := 0; i < maxAttempts; i++ {
		resp, err := http.Get(APIBaseURL)
		if err == nil {
			resp.Body.Close()
			fmt.Println("API server is running at", APIBaseURL)
			return cmd, nil
		}

		time.Sleep(500 * time.Millisecond)
	}

	return cmd, fmt.Errorf("API server did not start correctly after %d attempts", maxAttempts)
}

// Helper function to fetch data from the API
func fetchJSON(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

// Function to fetch all car models
func getCars() ([]CarModel, error) {
	var cars []CarModel
	err := fetchJSON(APIBaseURL+"/models", &cars)
	return cars, err
}

// Function to fetch all manufacturers
func getManufacturers() ([]Manufacturer, error) {
	var manufacturers []Manufacturer
	err := fetchJSON(APIBaseURL+"/manufacturers", &manufacturers)
	return manufacturers, err
}

// Function to fetch all categories
func getCategories() ([]Category, error) {
	var categories []Category
	err := fetchJSON(APIBaseURL+"/categories", &categories)
	return categories, err
}

// Function to fetch a single car by ID
func getCarByID(id int) (CarModel, error) {
	var car CarModel
	err := fetchJSON(fmt.Sprintf("%s/models/%d", APIBaseURL, id), &car)
	return car, err
}

// Function to check if a port is available
func isPortAvailable(port string) bool {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

// Function to find the next available port
func findAvailablePort(startPort string) string {
	// Try the specified port first
	if isPortAvailable(startPort) {
		return startPort
	}

	// If the specified port is not available, try the next 100 ports
	startPortNum, err := strconv.Atoi(startPort)
	if err != nil {
		// If there's an error parsing the port, default to 8080
		startPortNum = 8080
	}

	for port := startPortNum + 1; port < startPortNum+100; port++ {
		portStr := strconv.Itoa(port)
		if isPortAvailable(portStr) {
			return portStr
		}
	}

	// If no port is available, return a random high port as a last resort
	return strconv.Itoa(8000 + rand.Intn(1000))
}

// Main function
func main() {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	// Start the API server
	apiCmd, err := startAPIServer()
	if err != nil {
		log.Printf("Warning: %v", err)
		log.Println("Continuing without starting API server. Make sure it's running separately.")
	} else {
		// Ensure we clean up the API server when the main program exits
		defer func() {
			if apiCmd != nil && apiCmd.Process != nil {
				fmt.Println("Shutting down API server...")
				apiCmd.Process.Kill()
			}
		}()
	}

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = DefaultServerPort
	}

	// Find an available port
	port = findAvailablePort(port)

	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Static files (CSS, JS, images)
	fileServer := http.FileServer(http.Dir("./static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	// Proxy for API images
	r.Get("/api/images/{imageName}", func(w http.ResponseWriter, r *http.Request) {
		imageName := chi.URLParam(r, "imageName")
		resp, err := http.Get(fmt.Sprintf("%s/images/%s", APIBaseURL, imageName))
		if err != nil {
			http.Error(w, "Failed to get image from API", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		io.Copy(w, resp.Body)
	})

	// Routes
	r.Get("/", homeHandler)
	r.Get("/car/{id}", carDetailsHandler)
	r.Get("/compare", compareHandler)

	// Create static directory if it doesn't exist
	if err := os.MkdirAll("./static", 0755); err != nil {
		log.Fatalf("Failed to create static directory: %v", err)
	}

	// Create templates directory if it doesn't exist
	if err := os.MkdirAll("./templates", 0755); err != nil {
		log.Fatalf("Failed to create templates directory: %v", err)
	}

	// Start the server
	fmt.Printf("Web server starting on http://localhost:%s\n", port)
	fmt.Println("Press Ctrl+C to stop both servers")
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// Home page handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	var pageData PageData
	var err error

	// Get filter parameters
	filterParams := make(map[string]string)
	manufacturer := r.URL.Query().Get("manufacturer")
	category := r.URL.Query().Get("category")
	year := r.URL.Query().Get("year")

	if manufacturer != "" {
		filterParams["manufacturer"] = manufacturer
	}
	if category != "" {
		filterParams["category"] = category
	}
	if year != "" {
		filterParams["year"] = year
	}

	pageData.FilterParams = filterParams

	// Fetch data
	pageData.Cars, err = getCars()
	if err != nil {
		pageData.Error = fmt.Sprintf("Failed to fetch cars: %v", err)
		log.Printf("Error: %v", err)
	}

	pageData.Manufacturers, err = getManufacturers()
	if err != nil {
		pageData.Error = fmt.Sprintf("Failed to fetch manufacturers: %v", err)
		log.Printf("Error: %v", err)
	}

	pageData.Categories, err = getCategories()
	if err != nil {
		pageData.Error = fmt.Sprintf("Failed to fetch categories: %v", err)
		log.Printf("Error: %v", err)
	}

	// Apply filters if provided
	if len(filterParams) > 0 {
		var filteredCars []CarModel

		for _, car := range pageData.Cars {
			include := true

			// Filter by manufacturer
			if mID, ok := filterParams["manufacturer"]; ok {
				manufacturerID, _ := strconv.Atoi(mID)
				if car.ManufacturerID != manufacturerID {
					include = false
				}
			}

			// Filter by category
			if cID, ok := filterParams["category"]; ok {
				categoryID, _ := strconv.Atoi(cID)
				if car.CategoryID != categoryID {
					include = false
				}
			}

			// Filter by year
			if y, ok := filterParams["year"]; ok {
				yearVal, _ := strconv.Atoi(y)
				if car.Year != yearVal {
					include = false
				}
			}

			if include {
				filteredCars = append(filteredCars, car)
			}
		}

		pageData.Cars = filteredCars
	}

	// Parse and execute the template
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/home.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse template: %v", err), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout", pageData)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to execute template: %v", err), http.StatusInternalServerError)
		return
	}
}

// Car details page handler
func carDetailsHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid car ID", http.StatusBadRequest)
		return
	}

	car, err := getCarByID(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch car: %v", err), http.StatusInternalServerError)
		return
	}

	manufacturers, err := getManufacturers()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch manufacturers: %v", err), http.StatusInternalServerError)
		return
	}

	categories, err := getCategories()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch categories: %v", err), http.StatusInternalServerError)
		return
	}

	// Find manufacturer and category names
	var manufacturerName, categoryName string
	for _, m := range manufacturers {
		if m.ID == car.ManufacturerID {
			manufacturerName = m.Name
			break
		}
	}

	for _, c := range categories {
		if c.ID == car.CategoryID {
			categoryName = c.Name
			break
		}
	}

	data := struct {
		Car              CarModel
		ManufacturerName string
		CategoryName     string
	}{
		Car:              car,
		ManufacturerName: manufacturerName,
		CategoryName:     categoryName,
	}

	tmpl, err := template.ParseFiles("templates/layout.html", "templates/car_details.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse template: %v", err), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to execute template: %v", err), http.StatusInternalServerError)
		return
	}
}

// Compare page handler
func compareHandler(w http.ResponseWriter, r *http.Request) {
	car1IDStr := r.URL.Query().Get("car1")
	car2IDStr := r.URL.Query().Get("car2")

	if car1IDStr == "" || car2IDStr == "" {
		// If both car IDs aren't provided, show the compare selection page
		cars, err := getCars()
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to fetch cars: %v", err), http.StatusInternalServerError)
			return
		}

		tmpl, err := template.ParseFiles("templates/layout.html", "templates/compare_select.html")
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to parse template: %v", err), http.StatusInternalServerError)
			return
		}

		data := struct {
			Cars         []CarModel
			CompareError string
		}{
			Cars:         cars,
			CompareError: "",
		}

		err = tmpl.ExecuteTemplate(w, "layout", data)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to execute template: %v", err), http.StatusInternalServerError)
			return
		}
		return
	}

	// If both car IDs are provided, show the comparison
	car1ID, err := strconv.Atoi(car1IDStr)
	if err != nil {
		http.Error(w, "Invalid car 1 ID", http.StatusBadRequest)
		return
	}

	car2ID, err := strconv.Atoi(car2IDStr)
	if err != nil {
		http.Error(w, "Invalid car 2 ID", http.StatusBadRequest)
		return
	}

	car1, err := getCarByID(car1ID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch car 1: %v", err), http.StatusInternalServerError)
		return
	}

	car2, err := getCarByID(car2ID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch car 2: %v", err), http.StatusInternalServerError)
		return
	}

	manufacturers, err := getManufacturers()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch manufacturers: %v", err), http.StatusInternalServerError)
		return
	}

	categories, err := getCategories()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch categories: %v", err), http.StatusInternalServerError)
		return
	}

	// Find manufacturer and category names for both cars
	var manufacturer1Name, category1Name, manufacturer2Name, category2Name string

	for _, m := range manufacturers {
		if m.ID == car1.ManufacturerID {
			manufacturer1Name = m.Name
		}
		if m.ID == car2.ManufacturerID {
			manufacturer2Name = m.Name
		}
	}

	for _, c := range categories {
		if c.ID == car1.CategoryID {
			category1Name = c.Name
		}
		if c.ID == car2.CategoryID {
			category2Name = c.Name
		}
	}

	data := struct {
		Car1              CarModel
		Car2              CarModel
		Manufacturer1Name string
		Category1Name     string
		Manufacturer2Name string
		Category2Name     string
	}{
		Car1:              car1,
		Car2:              car2,
		Manufacturer1Name: manufacturer1Name,
		Category1Name:     category1Name,
		Manufacturer2Name: manufacturer2Name,
		Category2Name:     category2Name,
	}

	tmpl, err := template.ParseFiles("templates/layout.html", "templates/compare.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse template: %v", err), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to execute template: %v", err), http.StatusInternalServerError)
		return
	}
}

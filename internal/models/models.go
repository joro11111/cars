/*
Package models defines the data structures used throughout the Car Showcase application.
These models represent the core domain entities and match the API response structures.
*/
package models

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
	Cars            []CarModel            // List of car models
	Manufacturers   []Manufacturer        // List of manufacturers
	Categories      []Category            // List of categories
	SelectedCar     *CarModel             // Currently selected car (for details page)
	ComparisonCars  map[string]CarModel   // Cars being compared (for comparison page)
	Error           string                // Error message, if any
	FilterParams    map[string]string     // Parameters used for filtering cars
	CurrentYear     int                   // Current year for copyright notice
	Recommendations []RecommendationGroup // Recommended cars based on search history
}

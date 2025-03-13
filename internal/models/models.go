package models

// Manufacturer represents a car manufacturer/brand
// Contains basic information about the company that makes the cars
type Manufacturer struct {
	ID           int    `json:"id"`           // Unique identifier for the manufacturer
	Name         string `json:"name"`         // Name of the manufacturer (e.g., "Toyota", "BMW")
	Country      string `json:"country"`      // Country of origin
	FoundingYear int    `json:"foundingYear"` // Year the manufacturer was founded
}

// Category represents a car category or type
// Used to classify cars into different segments
type Category struct {
	ID   int    `json:"id"`   // Unique identifier for the category
	Name string `json:"name"` // Category name (e.g., "SUV", "Sedan", "Sports Car")
}

// Specifications contains the technical details of a car
// Stores performance and mechanical characteristics
type Specifications struct {
	Engine       string `json:"engine"`       // Engine type and size (e.g., "2.0L Turbo")
	Horsepower   int    `json:"horsepower"`   // Engine power in horsepower
	Transmission string `json:"transmission"` // Transmission type (e.g., "Automatic", "Manual")
	Drivetrain   string `json:"drivetrain"`   // Drivetrain configuration (e.g., "FWD", "AWD")
}

// CarModel represents a specific car model
// Contains all information about a particular car
type CarModel struct {
	ID             int            `json:"id"`             // Unique identifier for the car
	Name           string         `json:"name"`           // Model name (e.g., "Corolla", "3 Series")
	ManufacturerID int            `json:"manufacturerId"` // Reference to the manufacturer
	CategoryID     int            `json:"categoryId"`     // Reference to the category
	Year           int            `json:"year"`           // Model year
	Specifications Specifications `json:"specifications"` // Technical specifications
	Image          string         `json:"image"`          // Path to the car image
}

// PageData is a container for all data needed to render a page
// This structure is used to pass data from handlers to templates
type PageData struct {
	Cars            []CarModel            // List of cars to display
	Manufacturers   []Manufacturer        // List of all manufacturers
	Categories      []Category            // List of all categories
	SelectedCar     *CarModel             // Currently selected car (for detail pages)
	ComparisonCars  map[string]CarModel   // Cars being compared (for comparison pages)
	Error           string                // Error message to display (if any)
	FilterParams    map[string]string     // Current filter parameters
	CurrentYear     int                   // Current year (for copyright and calculations)
	Recommendations []RecommendationGroup // Recommended car groups based on user history
}

# Car Showcase Application

## Overview
A comprehensive web application for browsing and comparing various car models. The application provides an intuitive interface for users to explore car details, compare different models, and filter cars based on various criteria.

## Features
- **Car Gallery**: Browse through a collection of car models with images and basic specifications
- **Detailed Car Information**: View comprehensive details about each car including specifications, manufacturer information, and more
- **Comparison Tool**: Select and compare two cars side by side to compare specifications and features
- **Advanced Filtering**: Filter cars by manufacturer, category, year, and other criteria
- **Responsive Design**: Optimized for all devices - mobile, tablet, and desktop
- **Visual Feedback**: Interactive UI elements with hover effects and animations for better user experience

## Tech Stack
- **Backend**: Go (Golang) with the following packages:
  - chi router for HTTP routing
  - html/template for rendering
  - encoding/json for API communication
- **Frontend**:
  - HTML5
  - CSS3 with responsive design
  - Vanilla JavaScript for interactivity
  - Font Awesome for icons
  - Google Fonts for typography
- **Data Source**: Local JSON API server

## Project Structure
```
cars/
├── api/                # API server for data
├── cmd/                # Command-line applications
│   └── server/         # Main server application
│       └── main.go     # Entry point
├── internal/           # Internal packages
│   ├── api/            # API client
│   │   └── client.go
│   ├── handlers/       # HTTP handlers
│   │   ├── car.go
│   │   ├── comparison.go
│   │   └── home.go
│   ├── models/         # Data models
│   │   └── models.go
│   ├── router/         # Routing setup
│   │   └── router.go
│   └── templates/      # Template handling
│       └── templates.go
├── static/             # Static assets
│   ├── css/            # CSS stylesheets
│   ├── js/             # JavaScript files
│   └── taustaa.jpg     # Background image
├── templates/          # HTML templates
│   ├── layout.html     # Main layout template
│   ├── home.html       # Home page template
│   ├── car-details.html # Car details page template
│   ├── compare.html    # Compare selection page template
│   └── comparison.html # Comparison results page template
├── go.mod              # Go module file
└── go.sum              # Go dependencies checksum
```

## Setup and Running

### Prerequisites
- Go 1.16 or higher
- Node.js and npm (for the API server)

### Running the Application
1. Clone the repository
2. Start the application:
   ```
   cd cars
   go run cmd/server/main.go
   ```
3. The application will automatically start the API server if it's not already running
4. Access the application at http://localhost:8080 (or another port if specified)

### Port Configuration
The application automatically detects if the default port (8080) is in use and will increment until it finds an available port.

## Code Organization

### Modular Structure
The application is organized into several packages, each with a specific responsibility:

- **cmd/server**: Contains the main entry point and server initialization
- **internal/api**: Handles communication with the backend API
- **internal/models**: Defines data structures used throughout the application
- **internal/handlers**: Processes HTTP requests and returns appropriate responses
- **internal/router**: Sets up routes and connects them to handlers
- **internal/templates**: Manages template parsing and rendering

### Design Patterns
- **Dependency Injection**: Dependencies are passed to components rather than created within them
- **Handler Pattern**: HTTP handlers follow a consistent pattern for processing requests
- **Repository Pattern**: Data access is abstracted through the API client
- **Middleware Pattern**: Request processing is enhanced through middleware components

## License
© 2024 Autotorio - Car Showcase. All rights reserved.
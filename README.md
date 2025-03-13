# Autotorio - Web Based Car Explorer

A web application for showcasing and comparing car specifications. This application allows users to browse through a collection of cars, view detailed specifications, and compare multiple cars side by side.

## Features

- **Home Page**: Browse a catalog of available cars
- **Car Details**: View detailed specifications for individual cars
- **Compare Cars**: Select multiple cars to compare
- **Side-by-Side Comparison**: Analyze specifications of multiple cars in a comparison table
- **Contact Page**: Get in touch with the team

## Technology Stack

- **Backend**: Go (Golang)
- **Frontend**: HTML and CSS (with minimal JavaScript)
- **API**: Node.js server for car data
- **Routing**: Custom HTTP router based on Go's standard http package

## Project Structure

```
cars/
├── api/               # Node.js API server for car data
├── internal/          # Private application code
│   ├── api/           # API client for communicating with the data server
│   ├── handlers/      # HTTP handlers for each route
│   ├── models/        # Data models and types
│   ├── router/        # HTTP router configuration
│   └── templates/     # Template handling utilities
├── static/            # Static assets (CSS, JS, images)
├── templates/         # HTML templates
├── main.go            # Application entry point
└── go.mod             # Go module definition
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Node.js (for the API server)
- npm (for API server dependencies)

### Installation

1. Clone the repository:
   ```
   git clone https://github.com/yourusername/go-backend.git
   cd go-backend
   ```

2. Install API server dependencies:
   ```
   cd api
   npm install
   cd ..
   ```

3. Run the application:
   ```
   go run main.go
   ```

The application will automatically start the API server if it's not already running, find an available port, and start the web server. Visit `http://localhost:8080` (or whatever port is indicated in the console output) to access the application.

## Development

The application is designed to be developer-friendly with the following features:

- No JavaScript required for core functionality (works with JavaScript disabled)
- Automatic port finding if the default port is in use
- Flexible directory structure for different development environments
- Comprehensive error handling with custom error pages
- Clean separation of concerns between components

## Architecture

The application follows a clean architecture approach:

1. **Router Layer**: Handles HTTP routing using a custom router implementation
2. **Handler Layer**: Processes HTTP requests and responses
3. **API Client Layer**: Communicates with the data API
4. **Template Layer**: Renders HTML using Go templates
5. **Model Layer**: Defines data structures

## Credits
This project is collaborative effort of Johannes Roto and Kai Huikuri. 2025
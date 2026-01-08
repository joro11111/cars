# Autotorio - Web Based Car Explorer

A web application for showcasing and comparing car specifications. This application allows users to browse through a collection of cars, view detailed specifications, and compare multiple cars side by side.

## Features

- **Home Page**: Browse a catalog of available cars with search and filter options
- **Car Details**: View detailed specifications for individual cars
- **Compare Cars**: Select up to four cars to compare
- **Analytics**: Search memory, server logging
- **Image Caching**: Pre-loads and caches images for improved performance
- **Error Handling**: Custom 404 and 500 error pages
- **Automatic API Server**: Auto-starts the data API server if not already running

## Technology Stack

- **Backend**: Go 1.23.1
- **Frontend**: HTML, CSS
- **API**: Node.js server for car data fetching
- **Routing**: Custom HTTP router based on Go's standard http package
- **Caching**: In-memory caching for API data and rendered pages
- **Analytics**: Built-in system for tracking activities

## Project Structure

```
cars/
├── api/               # Node.js API server for car data
│   ├── data.json      # Car information in JSON format
│   ├── img/           # Car images
│   ├── main.js        # API server implementation
│   └── package.json   # Node.js dependencies
├── internal/          # Private application code
│   ├── api/           # API client for communicating with the data server
│   ├── handlers/      # HTTP handlers for each route
│   ├── models/        # Data models and types
│   ├── router/        # HTTP router configuration
│   └── templates/     # Template handling utilities
├── static/            # Static assets (CSS, images)
├── templates/         # HTML templates
│   ├── car_details.html   # Car details page template
│   ├── compare.html       # Car selection page template
│   ├── comparison.html    # Side-by-side comparison template
│   ├── contact.html       # Contact page template
│   ├── error.html         # Error page template
│   ├── home.html          # Home page template
│   └── layout.html        # Base layout template
├── analytics.log      # User activity logs
├── main.go            # Application entry point
├── server.log         # Server operation logs
└── go.mod             # Go module definition
```

## Getting Started

### Prerequisites

- Go 1.23.1 or higher
- Node.js (for the API server)
- npm (for API server dependencies)

### Installation

1. Clone the repository

2. Install API server dependencies:
   ```
   cd api
   npm install
   cd ..
   ```

3. Run the application in ./cars:
   ```
   go run main.go
   ```

The application will automatically start the API server if it's not already running, find an available port, and start the web server. Visit `http://localhost:8080` (or whatever port is indicated in the console output) to access the application.

## Development

The application is designed to be user friendly with the following features:

- Automatic port finding if the default port is in use
- Modular architecture for easy maintenance and extension
- Comprehensive error handling with custom error pages
- Development logs for debugging
- Analytics for tracking user behavior
- Image preloading for improved performance

## Architecture

The application follows a clean architecture approach:

1. **Router Layer**: Handles HTTP routing using a custom router implementation with regex-based path matching
2. **Handler Layer**: Processes HTTP requests and responses
3. **API Client Layer**: Communicates with the data API with built-in caching
4. **Template Layer**: Renders HTML using Go's template engine
5. **Model Layer**: Defines data structures and fetching logic
6. **Analytics System**: Search memory and system logging

### Caching System

The application implements three types of caches:
- **API Data Cache**: Caches car information with a 5-minute TTL
- **Page Cache**: Caches rendered HTML pages with a 2-minute TTL
- **Image Cache**: Preloads and caches images for smooth page loading

### Error Handling

The application provides custom error pages:
- **404 Not Found**: When a requested page doesn't exist
- **500 Internal Server Error**: When an unexpected error occurs

## Credits
This project is collaborative effort of Johannes Roto and Kai Huikuri

# cars

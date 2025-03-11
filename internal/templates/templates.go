/*
Package templates provides functionality for parsing and rendering HTML templates
for the Car Showcase application. It handles template loading, caching, and rendering
with appropriate data.
*/
package templates

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"time"
)

// Manager handles the loading and rendering of templates
type Manager struct {
	// Templates is a map of parsed templates
	Templates map[string]*template.Template
	// TemplateDir is the directory where templates are stored
	TemplateDir string
}

// NewManager creates a new template manager with the given template directory
func NewManager(templateDir string) *Manager {
	return &Manager{
		Templates:   make(map[string]*template.Template),
		TemplateDir: templateDir,
	}
}

// LoadTemplates loads all templates from the template directory
func (m *Manager) LoadTemplates() error {
	// Define the base layout template
	layoutFile := filepath.Join(m.TemplateDir, "layout.html")

	// Get all template files
	files, err := filepath.Glob(filepath.Join(m.TemplateDir, "*.html"))
	if err != nil {
		return fmt.Errorf("failed to find template files: %w", err)
	}

	// For each template file that is not the layout
	for _, file := range files {
		if file == layoutFile {
			continue
		}

		// Get the filename without extension as the template name
		name := filepath.Base(file)

		// Parse the template with the layout
		tmpl, err := template.New(name).Funcs(template.FuncMap{
			"formatNumber": func(n int) string {
				return fmt.Sprintf("%d", n)
			},
			"formatYear": func() int {
				return time.Now().Year()
			},
		}).ParseFiles(layoutFile, file)

		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", name, err)
		}

		// Store the template in the map
		m.Templates[name] = tmpl
		log.Printf("Loaded template: %s", name)
	}

	return nil
}

// RenderTemplate renders a template with the given data into a string
func (m *Manager) RenderTemplate(name string, data interface{}) (string, error) {
	// Get the template from the map
	tmpl, ok := m.Templates[name]
	if !ok {
		return "", fmt.Errorf("template %s not found", name)
	}

	// Create a buffer to store the rendered template
	var buf bytes.Buffer

	// Execute the template with the data
	err := tmpl.ExecuteTemplate(&buf, "layout", data)
	if err != nil {
		return "", fmt.Errorf("failed to render template %s: %w", name, err)
	}

	// Return the rendered template as a string
	return buf.String(), nil
}

// RenderTemplateToResponse renders a template with the given data directly to an HTTP response
func (m *Manager) RenderTemplateToResponse(w http.ResponseWriter, name string, data interface{}) error {
	// Get the template from the map
	tmpl, ok := m.Templates[name]
	if !ok {
		return fmt.Errorf("template %s not found", name)
	}

	// Set the content type
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Execute the template with the data directly to the response writer
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		return fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return nil
}

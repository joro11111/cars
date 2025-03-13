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

// templateFuncs defines custom functions that can be used in HTML templates
// These are made available to all templates handled by the Manager
var templateFuncs = template.FuncMap{
	// formatNumber converts an integer to a string representation
	"formatNumber": func(n int) string {
		return fmt.Sprintf("%d", n)
	},
	// formatYear returns the current year, useful for copyright notices
	"formatYear": func() int {
		return time.Now().Year()
	},
}

// Manager handles loading, caching, and rendering of HTML templates
// It provides a centralized way to manage all templates used in the application
type Manager struct {
	Templates   map[string]*template.Template // Map of template name to parsed template
	TemplateDir string                        // Directory containing template files
}

// NewManager creates a new template manager instance
// Parameters:
// - templateDir: Directory where template files are located
//
// Returns:
// - *Manager: A new template manager instance
func NewManager(templateDir string) *Manager {
	return &Manager{
		Templates:   make(map[string]*template.Template),
		TemplateDir: templateDir,
	}
}

// LoadTemplates loads all template files from the template directory
// It expects a layout.html file to be present and uses it as a base template
// for all other templates. Each template file becomes a named template that can
// be rendered independently.
//
// Returns:
// - error: Any error encountered while loading templates
func (m *Manager) LoadTemplates() error {
	layoutFile := filepath.Join(m.TemplateDir, "layout.html")

	// Check if layout file exists
	if _, err := http.Dir(m.TemplateDir).Open(filepath.Base(layoutFile)); err != nil {
		return fmt.Errorf("layout template not found: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(m.TemplateDir, "*.html"))
	if err != nil {
		return fmt.Errorf("failed to find template files: %w", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no template files found in %s", m.TemplateDir)
	}

	for _, file := range files {
		if file == layoutFile {
			continue
		}

		name := filepath.Base(file)

		tmpl, err := template.New(name).Funcs(templateFuncs).ParseFiles(layoutFile, file)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", name, err)
		}

		m.Templates[name] = tmpl
		log.Printf("Loaded template: %s", name)
	}

	return nil
}

// RenderTemplate renders the named template with the given data
// and returns the rendered HTML as a string
//
// Parameters:
// - name: Name of the template to render
// - data: Data to pass to the template
//
// Returns:
// - string: Rendered HTML
// - error: Any error encountered during rendering
func (m *Manager) RenderTemplate(name string, data interface{}) (string, error) {
	tmpl, ok := m.Templates[name]
	if !ok {
		return "", fmt.Errorf("template %s not found", name)
	}

	var buf bytes.Buffer

	err := tmpl.ExecuteTemplate(&buf, "layout", data)
	if err != nil {
		return "", fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return buf.String(), nil
}

// RenderTemplateToResponse renders the named template directly to the HTTP response
// It sets the appropriate content type and writes the rendered HTML to the response
//
// Parameters:
// - w: HTTP response writer
// - name: Name of the template to render
// - data: Data to pass to the template
//
// Returns:
// - error: Any error encountered during rendering
func (m *Manager) RenderTemplateToResponse(w http.ResponseWriter, name string, data interface{}) error {
	tmpl, ok := m.Templates[name]
	if !ok {
		return fmt.Errorf("template %s not found", name)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		return fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return nil
}

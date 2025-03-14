package router

import (
	"context"
	"net/http"
)

// contextKey is a type for context keys
type contextKey string

// paramContextKey is the key for route parameters in the request context
const paramContextKey contextKey = "routeParams"

// paramMap is a map of parameter names to values
type paramMap map[string]string

// WithParam adds a route parameter to the request's context
func WithParam(r *http.Request, name, value string) *http.Request {
	// Get existing params or create new map
	var params paramMap
	if p := r.Context().Value(paramContextKey); p != nil {
		params = p.(paramMap)
	} else {
		params = make(paramMap)
	}

	// Add the new parameter
	params[name] = value

	// Create a new context with the updated params
	ctx := context.WithValue(r.Context(), paramContextKey, params)

	// Return a new request with the updated context
	return r.WithContext(ctx)
}

// GetParam retrieves a route parameter value from the request's context
func GetParam(r *http.Request, name string) string {
	// Get params from context
	params, ok := r.Context().Value(paramContextKey).(paramMap)
	if !ok || params == nil {
		return ""
	}

	// Return the parameter value
	return params[name]
}

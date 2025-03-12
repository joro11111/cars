/*
Package models defines the data structures used throughout the Car Showcase application.
This file contains models related to search history and recommendations.
*/
package models

import (
	"time"
)

// SearchHistory represents a user's search history entry
type SearchHistory struct {
	ID        int       `json:"id"`        // Unique identifier
	UserID    string    `json:"userId"`    // Session ID or user ID
	Query     string    `json:"query"`     // Search query text
	Filters   string    `json:"filters"`   // JSON string of filters applied
	Timestamp time.Time `json:"timestamp"` // When the search was performed
}

// SearchRecommendation represents a recommendation based on search history
type SearchRecommendation struct {
	CarID       int     `json:"carId"`       // Car ID being recommended
	Reason      string  `json:"reason"`      // Why it's being recommended
	Relevance   float64 `json:"relevance"`   // Score indicating how relevant the recommendation is
	DisplayText string  `json:"displayText"` // Text to display to the user
}

// RecommendationGroup groups related recommendations
type RecommendationGroup struct {
	Title           string                 `json:"title"`           // Title for the group of recommendations
	Recommendations []SearchRecommendation `json:"recommendations"` // The recommendations in this group
}

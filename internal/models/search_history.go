package models

import (
	"time"
)

type SearchHistory struct {
	ID        int       `json:"id"`
	UserID    string    `json:"userId"`
	Query     string    `json:"query"`
	Filters   string    `json:"filters"`
	Timestamp time.Time `json:"timestamp"`
}

type SearchRecommendation struct {
	CarID       int     `json:"carId"`
	Reason      string  `json:"reason"`
	Relevance   float64 `json:"relevance"`
	DisplayText string  `json:"displayText"`
}

type RecommendationGroup struct {
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	Recommendations []SearchRecommendation `json:"recommendations"`
	SearchTerm      string                 `json:"searchTerm"`
}

package api

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

// AnalyticsEvent represents a user interaction event to be logged
type AnalyticsEvent struct {
	UserID    string            // Unique identifier for the user
	Action    string            // Action performed (e.g. "view", "search", "compare")
	Timestamp time.Time         // When the action occurred
	Metadata  map[string]string // Additional data about the event
}

// AnalyticsProcessor handles event processing asynchronously
type AnalyticsProcessor struct {
	eventChan   chan AnalyticsEvent // Channel for receiving events
	batchSize   int                 // Number of events to batch before processing
	flushDelay  time.Duration       // Max time to wait before processing a batch
	logFile     string              // File to write events to
	eventBuffer []AnalyticsEvent    // Buffer for batching events
	bufferMutex sync.Mutex          // Mutex for safely accessing the buffer
	wg          sync.WaitGroup      // WaitGroup for graceful shutdown
	quit        chan struct{}       // Channel for signaling shutdown
}

// NewAnalyticsProcessor creates a new analytics processor with the given configuration
// It starts the background goroutines for processing events
func NewAnalyticsProcessor(batchSize int, flushDelay time.Duration, logFile string) *AnalyticsProcessor {
	processor := &AnalyticsProcessor{
		eventChan:   make(chan AnalyticsEvent, 100),
		batchSize:   batchSize,
		flushDelay:  flushDelay,
		logFile:     logFile,
		eventBuffer: make([]AnalyticsEvent, 0, batchSize),
		quit:        make(chan struct{}),
	}

	// Start the background processor
	processor.wg.Add(1)
	go processor.processEvents()

	return processor
}

// LogEvent queues an event for processing
// This is a non-blocking operation to avoid impacting user experience
func (p *AnalyticsProcessor) LogEvent(userID, action string, metadata map[string]string) {
	event := AnalyticsEvent{
		UserID:    userID,
		Action:    action,
		Timestamp: time.Now(),
		Metadata:  metadata,
	}

	// Try to send the event, but don't block if the channel is full
	select {
	case p.eventChan <- event:
		// Event was sent successfully
	default:
		// Channel is full, log and drop the event
		log.Printf("Analytics channel full, dropping event: %s by %s", action, userID)
	}
}

// processEvents runs in a goroutine and handles batching and storing events
func (p *AnalyticsProcessor) processEvents() {
	defer p.wg.Done()

	ticker := time.NewTicker(p.flushDelay)
	defer ticker.Stop()

	for {
		select {
		case event := <-p.eventChan:
			// Add the event to the buffer
			p.bufferMutex.Lock()
			p.eventBuffer = append(p.eventBuffer, event)
			bufferFull := len(p.eventBuffer) >= p.batchSize
			p.bufferMutex.Unlock()

			// If the buffer is full, process the batch
			if bufferFull {
				p.flushEvents()
			}

		case <-ticker.C:
			// Time to flush events regardless of batch size
			p.flushEvents()

		case <-p.quit:
			// Shutdown signal received, flush any remaining events
			p.flushEvents()
			return
		}
	}
}

// flushEvents writes all buffered events to the log file
func (p *AnalyticsProcessor) flushEvents() {
	p.bufferMutex.Lock()
	defer p.bufferMutex.Unlock()

	if len(p.eventBuffer) == 0 {
		return
	}

	// Copy the buffer and reset it
	events := make([]AnalyticsEvent, len(p.eventBuffer))
	copy(events, p.eventBuffer)
	p.eventBuffer = p.eventBuffer[:0]

	// Process events in a separate goroutine to avoid blocking
	go func(eventsToProcess []AnalyticsEvent) {
		file, err := os.OpenFile(p.logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("Error opening analytics log file: %v", err)
			return
		}
		defer file.Close()

		for _, event := range eventsToProcess {
			// Convert event to JSON
			jsonData, err := json.Marshal(event)
			if err != nil {
				log.Printf("Error serializing event: %v", err)
				continue
			}

			// Write to log file with timestamp
			_, err = fmt.Fprintf(file, "%s\n", jsonData)
			if err != nil {
				log.Printf("Error writing to analytics log: %v", err)
			}
		}

		log.Printf("Processed %d analytics events", len(eventsToProcess))
	}(events)
}

// Shutdown gracefully stops the analytics processor
// It waits for all pending events to be processed
func (p *AnalyticsProcessor) Shutdown() {
	close(p.quit)
	p.wg.Wait()
}

// Global analytics processor instance
var analyticsProcessor *AnalyticsProcessor

// InitAnalytics initializes the global analytics processor
func InitAnalytics() {
	analyticsProcessor = NewAnalyticsProcessor(
		50,              // Process in batches of 50 events
		30*time.Second,  // Or every 30 seconds, whichever comes first
		"analytics.log", // Log file
	)
}

// LogAnalyticsEvent logs an event to the global analytics processor
func LogAnalyticsEvent(userID, action string, metadata map[string]string) {
	// Initialize if needed
	if analyticsProcessor == nil {
		InitAnalytics()
	}

	analyticsProcessor.LogEvent(userID, action, metadata)
}

// ShutdownAnalytics gracefully shuts down the analytics processor
func ShutdownAnalytics() {
	if analyticsProcessor != nil {
		analyticsProcessor.Shutdown()
	}
}

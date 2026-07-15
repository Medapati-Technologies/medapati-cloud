package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/detection/engine"
	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
)

var (
	mu           sync.Mutex
	latestEvents []events.Event
)

// GET /health
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "detection",
	})
}

func EvaluateHandler(w http.ResponseWriter, r *http.Request) {
	var t models.Telemetry

	switch r.Method {
	case http.MethodGet:
		// Hardcoded sample telemetry for quick browser testing
		t = models.Telemetry{
			CPUusage:    85,
			MemoryUsage: 60,
			ErrorRate:   6,
			Service:     true,
			Latency:     300,
		}

	case http.MethodPost:
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	result := engine.Evaluate(t)

	mu.Lock()
	latestEvents = result
	mu.Unlock()

	// Print to local console every time /evaluate is called
	if len(result) == 0 {
		fmt.Println("No Detection events generated")
	} else {
		for _, event := range result {
			fmt.Printf(
				"EventID = %s\nEventType = %s\nSource = %s\nTimestamp = %v\nPayload = %f\n\n",
				event.EventID,
				event.EventType,
				event.Source,
				event.Timestamp,
				event.Payload,
			)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if len(result) == 0 {
		json.NewEncoder(w).Encode(map[string]string{"message": "no detection events generated"})
		return
	}
	json.NewEncoder(w).Encode(result)
}

// GET /events/latest
func LatestEventsHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	if latestEvents == nil {
		json.NewEncoder(w).Encode([]events.Event{})
		return
	}
	json.NewEncoder(w).Encode(latestEvents)
}

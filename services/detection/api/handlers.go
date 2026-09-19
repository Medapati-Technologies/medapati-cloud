package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/detection/database"
	"github.com/medapati-cloud/medapati-cloud/services/detection/engine"
	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
	"gorm.io/gorm"
)

// GET /health
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "detection",
	})
}

// POST /evaluate
func EvaluateHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var t models.Telemetry

		if r.Method == http.MethodGet {
			t = models.Telemetry{
				CPUusage:     85,
				MemoryUsage:  60,
				ErrorRate:    6,
				ResponseTime: 300,
			}
		} else if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
				http.Error(w, "invalid request body", http.StatusBadRequest)
				return
			}
			defer r.Body.Close()
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		result := engine.Evaluate(t)

		// 🌟 FIX: Pass the category to SaveEvent
		for _, event := range result {
			category := database.GetCategoryFromPayload(event.Payload)

			if err := database.SaveEvent(db, event, "manual-test", category); err != nil {
				fmt.Printf("❌ Failed to save manual test event to DB: %v\n", err)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if len(result) == 0 {
			json.NewEncoder(w).Encode(map[string]string{"message": "no detection events generated"})
			return
		}
		json.NewEncoder(w).Encode(result)
	}
}

// GET /events/latest
func LatestEventsHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		records, err := database.GetLatestEvents(db)
		if err != nil {
			http.Error(w, "failed to fetch events", http.StatusInternalServerError)
			return
		}

		var events []models.Event
		for _, rec := range records {
			var payloadMap map[string]interface{}
			_ = json.Unmarshal([]byte(rec.Payload), &payloadMap)

			if payloadMap == nil {
				payloadMap = make(map[string]interface{})
			}

			// Ensure category and service are always present in the payload
			payloadMap["category"] = rec.Category
			payloadMap["service"] = rec.Service

			events = append(events, models.Event{
				EventID:       rec.EventID,
				EventType:     rec.EventType,
				Timestamp:     rec.Timestamp,
				Source:        rec.Source,
				TraceID:       rec.TraceID,
				DetectionID:   rec.DetectionID,
				CorrelationID: rec.CorrelationID,
				Payload:       payloadMap,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(events)
	}
}

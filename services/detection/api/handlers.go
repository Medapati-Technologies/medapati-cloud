package api

import (
	"encoding/json"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/detection/database"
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

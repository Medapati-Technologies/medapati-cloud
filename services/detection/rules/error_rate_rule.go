package rules

import (
	"fmt"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
)

func CheckErrorRate(rate float64, threshold float64) *models.Event {
	if rate > threshold {
		return &models.Event{
			EventID:     NewEventID(),
			EventType:   "DetectionCreated",
			Timestamp:   time.Now(),
			Source:      "DetectionService",
			TraceID:     " ",
			DetectionID: NewDetID(),
			Payload:     fmt.Sprintf("Error rate: %v", rate),
		}
	}
	return nil
}

package rules

import (
	"fmt"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
)

func CheckResponseTime(latency float64, threshold float64) *models.Event {
	if latency > threshold {
		return &models.Event{
			EventID:     NewEventID(),
			EventType:   "DetectionCreated",
			Timestamp:   time.Now(),
			Source:      "DetectionService",
			TraceID:     " ",
			DetectionID: NewDetID(),
			Payload:     fmt.Sprintf("Response Time: %v", latency),
		}
	}
	return nil
}

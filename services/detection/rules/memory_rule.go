package rules

import (
	"fmt"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
)

func CheckMemory(memory float64, threshold float64) *models.Event {
	if memory > threshold {
		return &models.Event{
			EventID:     NewEventID(),
			EventType:   "DetectionCreated",
			Timestamp:   time.Now(),
			Source:      "DetectionService",
			TraceID:     " ",
			DetectionID: NewDetID(),
			Payload:     fmt.Sprintf("Memory usage: %v", memory),
		}
	}
	return nil
}

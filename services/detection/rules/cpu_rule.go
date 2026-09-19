package rules

import (
	"fmt"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
)

func CheckCPU(cpu float64, threshold float64) *models.Event {
	if cpu > threshold {
		return &models.Event{
			EventID:     NewEventID(),
			EventType:   "DetectionCreated",
			Timestamp:   time.Now(),
			Source:      "DetectionService",
			TraceID:     " ",
			DetectionID: NewDetID(),
			Payload:     fmt.Sprintf("CPU usage: %v", cpu),
		}
	}
	return nil
}

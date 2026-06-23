package engine

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
)

func Evaluate(t models.Telemetry) []events.Event {
	var result []events.Event

	if t.CPUusage > 80 {
		result = append(result, events.Event{
			EventID:       "evt-001",
			EventType:     "HighCPU",
			Timestamp:     time.Now(),
			Source:        "DetectionService",
			CorrelationID: "corr-001",
		})
	}

	return result
}

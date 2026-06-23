package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckMemory(memory float64) *events.Event {
	if memory > 80 {
		return &events.Event{
			EventID:       "evt-003",
			EventType:     "High Memory usage.",
			Timestamp:     time.Now(),
			Source:        "DetectionService",
			CorrelationID: "corr-003",
			Payload:       memory,
		}
	}
	return nil
}

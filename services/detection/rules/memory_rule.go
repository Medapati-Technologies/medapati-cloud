package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckMemory(memory float64, threshold float64) *events.Event {
	if memory > threshold {
		return &events.Event{
			EventID:   NewEventID(),
			EventType: "High Memory usage.",
			Timestamp: time.Now(),
			Source:    "DetectionService",
			Payload:   memory,
		}
	}
	return nil
}

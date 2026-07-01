package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckErrorRate(rate float64, threshold float64) *events.Event {
	if rate > threshold {
		return &events.Event{
			EventID:   NewEventID(),
			EventType: "High Error rate.",
			Timestamp: time.Now(),
			Source:    "DetectionService",
			Payload:   rate,
		}
	}
	return nil
}

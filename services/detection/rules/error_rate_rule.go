package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckErrorRate(rate float64) *events.Event {
	if rate > 5 {
		return &events.Event{
			EventID:       "evt-002",
			EventType:     "High Error rate.",
			Timestamp:     time.Now(),
			Source:        "DetectionService",
			CorrelationID: "corr-002",
			Payload:       rate,
		}
	}
	return nil
}

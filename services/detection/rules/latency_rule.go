package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckLatency(latency float64, threshold float64) *events.Event {
	if latency > threshold {
		return &events.Event{
			EventID:   NewEventID(),
			EventType: "High latency",
			Timestamp: time.Now(),
			Source:    "DetectionService",
			Payload:   latency,
		}
	}
	return nil
}

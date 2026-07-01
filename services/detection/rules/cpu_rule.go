package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckCPU(cpu float64, threshold float64) *events.Event {
	if cpu > threshold {
		return &events.Event{
			EventID:   NewEventID(),
			EventType: "High cpu usage.",
			Timestamp: time.Now(),
			Source:    "DetectionService",
			Payload:   cpu,
		}
	}
	return nil
}

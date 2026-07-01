package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckService(status bool) *events.Event {
	if !status {
		return &events.Event{
			EventID:   NewEventID(),
			EventType: "Service down.",
			Timestamp: time.Now(),
			Source:    "DetectionService",
			Payload:   status,
		}
	}
	return nil
}

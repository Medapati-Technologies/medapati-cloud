package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckService(status bool) *events.Event {
	if !status {
		return &events.Event{
			EventID:       "evt-004",
			EventType:     "Service down.",
			Timestamp:     time.Now(),
			Source:        "DetectionService",
			CorrelationID: "corr-004",
			Payload:       status,
		}
	}
	return nil
}

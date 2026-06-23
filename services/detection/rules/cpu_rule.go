package rules

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func CheckCPU(cpu float64) *events.Event {
	if cpu > 80 {
		return &events.Event{
			EventID:       "evt-001",
			EventType:     "High cpu usage.",
			Timestamp:     time.Now(),
			Source:        "DetectionService",
			CorrelationID: "corr-001",
			Payload:       cpu,
		}
	}
	return nil
}

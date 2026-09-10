// pkg/events/event.go
package events

import (
	"encoding/json"
	"fmt"
	"time"
)

type Event struct {
	EventID       string      `json:"event_id"`
	EventType     string      `json:"event_type"`
	Timestamp     time.Time   `json:"timestamp"`
	Source        string      `json:"source"`
	TraceID       string      `json:"trace_id"`
	CorrelationID string      `json:"correlation_id"`
	Payload       interface{} `json:"payload"`
}

func New(
	eventType string,
	source string,
	traceID string,
	correlationID string,
	payload interface{},
) ([]byte, error) {
	event := Event{
		EventID:       fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		EventType:     eventType,
		Timestamp:     time.Now(),
		Source:        source,
		TraceID:       traceID,
		CorrelationID: correlationID,
		Payload:       payload,
	}

	return json.Marshal(event)
}

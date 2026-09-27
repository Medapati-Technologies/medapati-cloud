package models

import "time"

type Event struct {
	EventID       string      `json:"event_id"`   // unique ID for this event
	EventType     string      `json:"event_type"` // e.g. "telemetry.received"
	Timestamp     time.Time   `json:"timestamp"`  // when it happened
	Source        string      `json:"source"`     // which service sent this
	TraceID       string      `json:"trace_id"`
	DetectionID   string      `json:"detection_id"`
	CorrelationID string      `json:"correlation_id"` // links related events together
	Payload       interface{} `json:"payload"`        // the actual data
}

package models

import (
	"time"
)

// ReplaySession represents a replay record stored in PostgreSQL, grouped by
// TraceID. It holds the session-level metadata for a trace; the events
// themselves live in the replay_sessions.events JSONB column and are read
// back through the repository as []events.Event.
type ReplaySession struct {
	ID                 string     `json:"id"`
	TraceID            string     `json:"trace_id"`
	CorrelationID      string     `json:"correlation_id,omitempty"`
	Status             string     `json:"status"`
	EventCount         int        `json:"event_count"`
	StartedAt          time.Time  `json:"started_at"`
	LastEventTimestamp time.Time  `json:"last_event_timestamp"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
}

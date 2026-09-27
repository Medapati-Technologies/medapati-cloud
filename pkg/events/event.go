// pkg/events/event.go
package events

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Event is the canonical envelope every service uses to publish and
// consume platform events (Blueprint §11).
//
// TraceID is generated once, at simulation-service, and threaded
// unchanged through every event in a run — it's what lets Replay
// reconstruct the full timeline from the very first event, even
// before correlation has happened.
//
// CorrelationID is optional. It may be empty on early lifecycle events
// and, once assigned by an orchestrating service, is propagated unchanged
// through downstream events.
type Event struct {
	EventID       string          `json:"eventId"`
	EventType     string          `json:"eventType"`
	Timestamp     time.Time       `json:"timestamp"`
	Source        string          `json:"source"`
	TraceID       string          `json:"traceId"`
	CorrelationID string          `json:"correlationId,omitempty"`
	Payload       json.RawMessage `json:"payload"`
}

// New builds a well-formed Event with a generated EventID and current
// UTC timestamp, so no service ever hand-rolls the envelope.
//
// traceID is required for every call — pass the incoming event's
// TraceID if you're reacting to one, or generate a fresh one only if
// you are simulation-service originating a brand-new run.
//
// correlationID may be empty for early lifecycle events. Once a value has
// been assigned, downstream services should pass through the CorrelationID
// received on the event they're reacting to.
func New(eventType, source, traceID, correlationID string, payload any) (Event, error) {
	if traceID == "" {
		return Event{}, fmt.Errorf("events: traceID is required")
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, fmt.Errorf("events: failed to marshal payload: %w", err)
	}

	return Event{
		EventID:       "evt-" + uuid.NewString(),
		EventType:     eventType,
		Timestamp:     time.Now().UTC(),
		Source:        source,
		TraceID:       traceID,
		CorrelationID: correlationID,
		Payload:       raw,
	}, nil
}

// NewTraceID generates a fresh TraceID. Only simulation-service should
// call this — every other service should be threading through the
// TraceID from the event it's reacting to, not minting a new one.
func NewTraceID() string {
	return "trace-" + uuid.NewString()
}

// NewCorrelationID generates a fresh CorrelationID for an originating or
// orchestrating service when no upstream value exists.
func NewCorrelationID() string {
	return "corr-" + uuid.NewString()
}

// Validate ensures the event envelope is complete enough to process.
func (e Event) Validate() error {
	if e.EventID == "" {
		return fmt.Errorf("events: eventID is required")
	}
	if e.EventType == "" {
		return fmt.Errorf("events: eventType is required")
	}
	if e.Source == "" {
		return fmt.Errorf("events: source is required")
	}
	if e.TraceID == "" {
		return fmt.Errorf("events: traceID is required")
	}
	if e.Timestamp.IsZero() {
		return fmt.Errorf("events: timestamp is required")
	}
	return nil
}

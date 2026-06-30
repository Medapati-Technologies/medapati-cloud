package events

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

const (
	VersionV1        = "v1"
	SubjectReplay    = "events.replay"
	SubjectTelemetry = "events.telemetry"
)

type Event struct {
<<<<<<< HEAD
	EventID       string      `json:"event_id"`       // unique ID for this event
	EventType     string      `json:"event_type"`     // e.g. "telemetry.received"
	Timestamp     time.Time   `json:"timestamp"`      // when it happened
	Source        string      `json:"source"`         // which service sent this
	CorrelationID string      `json:"correlation_id"` // links related events together
	Payload       interface{} `json:"payload"`        // the actual data
=======
	EventID       string          `json:"event_id"`
	EventType     string          `json:"event_type"`
	Timestamp     time.Time       `json:"timestamp"`
	Source        string          `json:"source"`
	CorrelationID string          `json:"correlation_id,omitempty"`
	Version       string          `json:"version"`
	Payload       json.RawMessage `json:"payload,omitempty"`
}

func NewEvent(eventType, source, correlationID string, payload any) (Event, error) {
	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}

	return Event{
		EventID:       newEventID(),
		EventType:     eventType,
		Timestamp:     time.Now().UTC(),
		Source:        source,
		CorrelationID: correlationID,
		Version:       VersionV1,
		Payload:       rawPayload,
	}, nil
}

func (e Event) Validate() error {
	if e.EventID == "" {
		return errors.New("event id is required")
	}
	if e.EventType == "" {
		return errors.New("event type is required")
	}
	if e.Source == "" {
		return errors.New("event source is required")
	}
	if e.Timestamp.IsZero() {
		return errors.New("event timestamp is required")
	}
	if e.Version == "" {
		return errors.New("event version is required")
	}
	if len(e.Payload) > 0 && !json.Valid(e.Payload) {
		return errors.New("event payload must be valid json")
	}

	return nil
}

func (e Event) Marshal() ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(e)
}

func newEventID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return time.Now().UTC().Format("20060102T150405.000000000")
	}

	return hex.EncodeToString(bytes[:])
>>>>>>> 16c3000 (Replay Sprint01)
}

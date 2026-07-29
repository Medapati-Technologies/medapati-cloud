// pkg/events/validation.go
//
// Structural validation for platform events, per PRD §10.2 (event-driven
// principles) and Integration Principles §6.4 ("Validate incoming requests
// and events"). Validate is the single fail-fast gate every event passes
// through before it is allowed onto — or accepted off of — a NATS subject.
//
// pkg/nats calls Validate on every Publish (see pkg/nats/nats.go) so that a
// malformed event never leaves a service. Individual services may also call
// Validate defensively inside a Subscribe handler before acting on an event.
//
// TraceID vs CorrelationID (see TraceID & CorrelationID Clarification):
//   - TraceID is required on every event, with no exceptions. It is
//     generated once by simulation-service and passed through unchanged by
//     every downstream service, so Replay can reconstruct a full timeline
//     regardless of whether correlation ever grouped anything.
//   - CorrelationID is optional. It is legitimately empty on
//     failure.simulated, telemetry.generated, and detection.created, and is
//     only populated starting at correlation-service, once its grouping
//     algorithm has run. Validate does NOT require CorrelationID — doing so
//     would reject every valid event upstream of correlation-service.
package events

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Sentinel errors so callers (and tests) can check the failure category
// with errors.Is instead of parsing message strings.
var (
	ErrMissingEventID   = errors.New("events: eventId is required")
	ErrMissingEventType = errors.New("events: eventType is required")
	ErrMissingSource    = errors.New("events: source is required")
	ErrMissingTraceID   = errors.New("events: traceId is required")
	ErrZeroTimestamp    = errors.New("events: timestamp must be set")
	ErrUnknownEventType = errors.New("events: eventType is not a recognized event type")
	ErrInvalidPayload   = errors.New("events: payload must be valid, non-null JSON")
)

// Validate checks that an Event satisfies the canonical envelope contract
// defined in event.go / subjects.go (Blueprint §11):
//
//   - EventID, EventType, Source, and TraceID are non-empty
//   - Timestamp has been set (not the zero value)
//   - EventType is one of the known EventType* constants in subjects.go
//   - Payload is present and contains structurally valid JSON
//
// CorrelationID is deliberately NOT validated here. It is optional and is
// expected to be empty for every event upstream of correlation-service (see
// failure.simulated, telemetry.generated, detection.created in the
// lifecycle table). Rejecting those events for lacking a CorrelationID
// would be incorrect — a service should not "fix" this by generating an
// early value; only correlation-service is allowed to call
// events.NewCorrelationID().
//
// Validate performs no business-logic checks (e.g. whether a payload's
// fields are semantically correct) — that responsibility stays with each
// domain service, per Service Isolation (Architecture Spec §3.3).
func Validate(e Event) error {
	if e.EventID == "" {
		return ErrMissingEventID
	}

	if e.EventType == "" {
		return ErrMissingEventType
	}

	if e.Source == "" {
		return ErrMissingSource
	}

	if e.TraceID == "" {
		return ErrMissingTraceID
	}

	if e.Timestamp.IsZero() {
		return ErrZeroTimestamp
	}

	if !isKnownEventType(e.EventType) {
		return fmt.Errorf("%w: %q (event %s)", ErrUnknownEventType, e.EventType, e.EventID)
	}

	if len(e.Payload) == 0 || !json.Valid(e.Payload) {
		return fmt.Errorf("%w (event %s)", ErrInvalidPayload, e.EventID)
	}

	// CorrelationID: intentionally not checked. Empty is valid for
	// failure.simulated, telemetry.generated, and detection.created;
	// non-empty is valid from correlation.completed onward. Either state
	// is acceptable at this layer.

	return nil
}

// isKnownEventType reports whether eventType matches one of the
// EventType* constants declared in subjects.go. It reuses
// SubjectForEventType rather than duplicating the lookup table, so the
// two files can never drift out of sync.
func isKnownEventType(eventType string) bool {
	_, ok := SubjectForEventType(eventType)
	return ok
}

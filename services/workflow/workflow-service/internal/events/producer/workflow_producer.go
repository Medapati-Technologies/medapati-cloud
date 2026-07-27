// Package producer implements service.EventProducer over NATS,
// publishing WorkflowStarted and WorkflowCompleted using the shared
// Medapati Cloud event envelope shape defined in Phase 5.
package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"workflow-service/internal/model"
	"workflow-service/internal/service"
)

// Envelope mirrors the shared Medapati Cloud event envelope that the
// Engineering Blueprint attributes to a platform-wide pkg/events
// package (built by Core in Sprint 01).
//
// ASSUMPTION: pkg/events itself isn't available in this build --
// it's owned and versioned by Core, outside this service's
// repository, and wasn't provided as part of these sprint documents.
// This is a local, wire-compatible copy of its shape: eventId,
// eventType, timestamp, source, correlationId, payload -- matching
// the "shared Medapati Cloud event contract" the sprint plans
// reference. In the real monorepo, this type and newEnvelope should
// be deleted in favor of a direct import of pkg/events; the JSON
// produced on the wire is identical either way, so no consumer would
// notice the swap.
// workflowSubject is the NATS subject workflow-service publishes all
// of its events on, per the shared "events.<producer-domain>"
// convention in the Shared Keywords, Variables & Contracts Reference.
const workflowSubject = "events.workflow"

type Envelope struct {
	EventID       string          `json:"eventId"`
	EventType     string          `json:"eventType"`
	Timestamp     time.Time       `json:"timestamp"`
	Source        string          `json:"source"`
	CorrelationID string          `json:"correlationId"`
	Payload       json.RawMessage `json:"payload"`
}

func newEnvelope(eventType, source, correlationID string, payload interface{}) (Envelope, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, fmt.Errorf("producer: marshal payload: %w", err)
	}
	return Envelope{
		EventID:       uuid.New().String(),
		EventType:     eventType,
		Timestamp:     time.Now().UTC(),
		Source:        source,
		CorrelationID: correlationID,
		Payload:       raw,
	}, nil
}

// natsProducer implements service.EventProducer over a NATS core
// (non-JetStream) connection -- consistent with an MVP that doesn't
// yet need message replay/persistence at the bus level; Replay
// Service's job of reconstructing history is handled by consuming
// events as they happen, not by re-reading a NATS stream later.
type natsProducer struct {
	conn   *nats.Conn
	source string
}

// NewNATSProducer constructs a service.EventProducer. source is this
// service's identity as it should appear in every event's "source"
// field (see config.Config.ServiceName).
func NewNATSProducer(conn *nats.Conn, source string) service.EventProducer {
	return &natsProducer{conn: conn, source: source}
}

// stepPayload is the wire shape of one workflow step inside
// WorkflowStarted -- intentionally leaner than the full domain
// model.WorkflowStep (no id/status/output), since Recovery Service
// only needs to know what to do, not this service's internal
// bookkeeping about it.
type stepPayload struct {
	StepOrder  int             `json:"stepOrder"`
	ActionType string          `json:"actionType"`
	Input      json.RawMessage `json:"input"`
}

type workflowStartedPayload struct {
	WorkflowID    string        `json:"workflowId"`
	IncidentID    string        `json:"incidentId"`
	Name          string        `json:"name"`
	TriggerSource string        `json:"triggerSource"`
	Steps         []stepPayload `json:"steps"`
	StartedAt     *time.Time    `json:"startedAt"`
}

// PublishWorkflowStarted publishes to the "events.workflow" subject,
// per the shared Medapati Cloud NATS subject convention
// ("events.<producer-domain>", not per-event-type) documented in the
// Shared Keywords, Variables & Contracts Reference.
func (p *natsProducer) PublishWorkflowStarted(ctx context.Context, w *model.Workflow) error {
	payload := workflowStartedPayload{
		WorkflowID:    w.ID,
		IncidentID:    w.IncidentID,
		Name:          w.Name,
		TriggerSource: w.TriggerSource,
		Steps:         stepPayloadsFrom(w.Steps),
		StartedAt:     w.StartedAt,
	}
	return p.publish(ctx, workflowSubject, "WorkflowStarted", w.CorrelationID, payload)
}

func stepPayloadsFrom(steps []model.WorkflowStep) []stepPayload {
	out := make([]stepPayload, 0, len(steps))
	for _, s := range steps {
		out = append(out, stepPayload{StepOrder: s.StepOrder, ActionType: s.ActionType, Input: s.Input})
	}
	return out
}

type stepSummary struct {
	StepOrder  int    `json:"stepOrder"`
	ActionType string `json:"actionType"`
	Status     string `json:"status"`
}

type workflowCompletedPayload struct {
	WorkflowID   string        `json:"workflowId"`
	IncidentID   string        `json:"incidentId"`
	Status       string        `json:"status"`
	StartedAt    *time.Time    `json:"startedAt"`
	CompletedAt  *time.Time    `json:"completedAt"`
	DurationMs   int64         `json:"durationMs"`
	StepsSummary []stepSummary `json:"stepsSummary"`
}

// PublishWorkflowCompleted also publishes to "events.workflow" (same
// subject as PublishWorkflowStarted -- the shared contract keys
// subjects by producer domain, not by event type; EventType in the
// envelope is what distinguishes them). Status in the payload may be
// "completed", "failed", or "cancelled" -- see the Phase 5 design
// decision to fold all three terminal outcomes into this one event
// rather than inventing extra event types not in the shared contract.
func (p *natsProducer) PublishWorkflowCompleted(ctx context.Context, w *model.Workflow) error {
	var durationMs int64
	if w.StartedAt != nil && w.CompletedAt != nil {
		durationMs = w.CompletedAt.Sub(*w.StartedAt).Milliseconds()
	}

	payload := workflowCompletedPayload{
		WorkflowID:   w.ID,
		IncidentID:   w.IncidentID,
		Status:       string(w.Status),
		StartedAt:    w.StartedAt,
		CompletedAt:  w.CompletedAt,
		DurationMs:   durationMs,
		StepsSummary: stepSummariesFrom(w.Steps),
	}
	return p.publish(ctx, workflowSubject, "WorkflowCompleted", w.CorrelationID, payload)
}

func stepSummariesFrom(steps []model.WorkflowStep) []stepSummary {
	out := make([]stepSummary, 0, len(steps))
	for _, s := range steps {
		out = append(out, stepSummary{StepOrder: s.StepOrder, ActionType: s.ActionType, Status: string(s.Status)})
	}
	return out
}

// publish builds the envelope and sends it. NATS core's Publish call
// is fire-and-forget and doesn't take a context itself; ctx is
// accepted here for interface consistency and to leave room for a
// future switch to JetStream's context-aware publish without changing
// every call site again.
func (p *natsProducer) publish(_ context.Context, subject, eventType, correlationID string, payload interface{}) error {
	envelope, err := newEnvelope(eventType, p.source, correlationID, payload)
	if err != nil {
		return err
	}
	data, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("producer: marshal envelope: %w", err)
	}
	if err := p.conn.Publish(subject, data); err != nil {
		return fmt.Errorf("producer: publish to %s: %w", subject, err)
	}
	return nil
}

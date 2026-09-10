// Package producer implements service.EventProducer over NATS,
// publishing WorkflowStarted and WorkflowCompleted using the shared
// Medapati Cloud event envelope shape defined in Phase 5.
package producer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

const workflowSubject = "events.workflow"

// natsProducer implements service.EventProducer over a NATS core
// (non-JetStream) connection -- consistent with an MVP that doesn't
// yet need message replay/persistence at the bus level; Replay
// Service's job of reconstructing history is handled by consuming
// events as they happen, not by re-reading a NATS stream later.
type natsProducer struct {
	nats   *sharednats.Client
	source string
}

// NewNATSProducer constructs a service.EventProducer. source is this
// service's identity as it should appear in every event's "source"
// field (see config.Config.ServiceName).
func NewNATSProducer(natsClient *sharednats.Client, source string) service.EventProducer {
	return &natsProducer{
		nats:   natsClient,
		source: source,
	}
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

	event, err := events.New(
		"WorkflowStarted",
		p.source,
		w.TraceID,
		w.CorrelationID,
		payload,
	)
	if err != nil {
		return err
	}

	return p.nats.Publish(workflowSubject, event)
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
		StepsSummary: nil,
	}

	event, err := events.New(
		"WorkflowCompleted",
		p.source,
		w.TraceID,
		w.CorrelationID,
		payload,
	)
	if err != nil {
		return err
	}

	return p.nats.Publish(workflowSubject, event)
}

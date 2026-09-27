package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"
)

// WorkflowSelectedSubject is the subject consumed by Recovery Service.
const WorkflowSelectedSubject = "workflow.selected"

type natsProducer struct {
	nats   *sharednats.Client
	source string
}

func NewNATSProducer(natsClient *sharednats.Client, source string) service.EventProducer {
	return &natsProducer{nats: natsClient, source: source}
}

type recoveryStep struct {
	Step        int    `json:"step"`
	Description string `json:"description"`
}

type workflowStartedPayload struct {
	WorkflowID string         `json:"workflowId"`
	IncidentID string         `json:"incidentId"`
	Action     string         `json:"action"`
	Target     string         `json:"target"`
	Steps      []recoveryStep `json:"steps,omitempty"`
}

// PublishWorkflowStarted emits Recovery Service's existing request contract:
// WorkflowStarted on workflow.selected.
func (p *natsProducer) PublishWorkflowStarted(_ context.Context, w *model.Workflow) error {
	if p.nats == nil {
		return fmt.Errorf("producer: NATS client is nil")
	}
	if len(w.Steps) == 0 {
		return fmt.Errorf("producer: workflow %s has no recovery steps", w.ID)
	}

	action, target, err := recoveryAction(w.Steps[0])
	if err != nil {
		return err
	}
	steps := make([]recoveryStep, 0, len(w.Steps))
	for _, step := range w.Steps {
		steps = append(steps, recoveryStep{Step: step.StepOrder, Description: step.Description})
	}

	return p.publish(sharedevents.EventTypeWorkflowStarted, w, workflowStartedPayload{
		WorkflowID: w.ID,
		IncidentID: w.IncidentID,
		Action:     action,
		Target:     target,
		Steps:      steps,
	})
}

type workflowCompletedPayload struct {
	WorkflowID  string     `json:"workflowId"`
	IncidentID  string     `json:"incidentId"`
	Status      string     `json:"status"`
	StartedAt   *time.Time `json:"startedAt,omitempty"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}

func (p *natsProducer) PublishWorkflowCompleted(_ context.Context, w *model.Workflow) error {
	return p.publish(sharedevents.EventTypeWorkflowCompleted, w, workflowCompletedPayload{
		WorkflowID:  w.ID,
		IncidentID:  w.IncidentID,
		Status:      string(w.Status),
		StartedAt:   w.StartedAt,
		CompletedAt: w.CompletedAt,
	})
}

func (p *natsProducer) publish(eventType string, w *model.Workflow, payload interface{}) error {
	if p.nats == nil {
		return fmt.Errorf("producer: NATS client is nil")
	}
	event, err := sharedevents.New(eventType, p.source, w.TraceID, w.CorrelationID, payload)
	if err != nil {
		return fmt.Errorf("producer: create %s: %w", eventType, err)
	}
	if err := p.nats.Publish(WorkflowSelectedSubject, event); err != nil {
		return fmt.Errorf("producer: publish %s: %w", eventType, err)
	}
	return nil
}

func recoveryAction(step model.WorkflowStep) (string, string, error) {
	var input struct {
		Action string `json:"action"`
		Target string `json:"target"`
	}
	if err := json.Unmarshal(step.Input, &input); err != nil {
		return "", "", fmt.Errorf("producer: decode recovery step: %w", err)
	}
	if input.Action == "" || input.Target == "" {
		return "", "", fmt.Errorf("producer: recovery action and target are required")
	}
	return input.Action, input.Target, nil
}

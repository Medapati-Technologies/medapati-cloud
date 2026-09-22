package events

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/nats-io/nats.go"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
)

// WorkflowStep is one step from the workflow database's stored step order.
// Workflow may send steps either as plain strings
// ("steps": ["Restart payment service", ...]) or as objects
// ("steps": [{"step": 1, "description": "Restart payment service"}]).
type WorkflowStep struct {
	Step        int    `json:"step,omitempty"`
	Description string `json:"description"`
}

func (s *WorkflowStep) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		s.Description = text
		return nil
	}

	type plain WorkflowStep

	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}

	*s = WorkflowStep(p)

	return nil
}

// WorkflowStartedPayload is the payload Recovery receives from Workflow.
//
// Required: workflowId, incidentId, action, target.
// Steps is the ordered step list stored in the workflow database.
// TraceID and CorrelationID come from the shared event envelope.
type WorkflowStartedPayload struct {
	WorkflowID string         `json:"workflowId"`
	IncidentID string         `json:"incidentId"`
	Action     string         `json:"action"`
	Target     string         `json:"target"`
	Steps      []WorkflowStep `json:"steps,omitempty"`
}

// StepDescriptions returns the step descriptions in execution order.
func (p WorkflowStartedPayload) StepDescriptions() []string {
	steps := make([]WorkflowStep, len(p.Steps))
	copy(steps, p.Steps)

	sort.SliceStable(steps, func(i, j int) bool {
		return steps[i].Step < steps[j].Step
	})

	descriptions := make([]string, 0, len(steps))

	for _, step := range steps {
		if d := strings.TrimSpace(step.Description); d != "" {
			descriptions = append(descriptions, d)
		}
	}

	return descriptions
}

// DecodeWorkflowStarted decodes the WorkflowStarted event payload.
func DecodeWorkflowStarted(
	event sharedevents.Event,
) (WorkflowStartedPayload, error) {

	if event.EventType != sharedevents.EventTypeWorkflowStarted {
		return WorkflowStartedPayload{}, fmt.Errorf(
			"unexpected event type %q",
			event.EventType,
		)
	}

	// Event.Payload is interface{}, not []byte.
	// Convert it to JSON before unmarshalling.
	payloadBytes, err := json.Marshal(event.Payload)
	if err != nil {
		return WorkflowStartedPayload{}, fmt.Errorf(
			"marshal WorkflowStarted payload: %w",
			err,
		)
	}

	var payload WorkflowStartedPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return WorkflowStartedPayload{}, fmt.Errorf(
			"decode WorkflowStarted payload: %w",
			err,
		)
	}

	if strings.TrimSpace(payload.WorkflowID) == "" {
		return WorkflowStartedPayload{}, fmt.Errorf(
			"WorkflowStarted payload is missing workflowId",
		)
	}

	if strings.TrimSpace(payload.IncidentID) == "" {
		return WorkflowStartedPayload{}, fmt.Errorf(
			"WorkflowStarted payload is missing incidentId",
		)
	}

	if strings.TrimSpace(payload.Action) == "" {
		return WorkflowStartedPayload{}, fmt.Errorf(
			"WorkflowStarted payload is missing action",
		)
	}

	if strings.TrimSpace(payload.Target) == "" {
		return WorkflowStartedPayload{}, fmt.Errorf(
			"WorkflowStarted payload is missing target",
		)
	}

	return payload, nil
}

// SubscribeToWorkflowEvents consumes WorkflowStarted from Workflow Service.
//
// The subject is resolved from the shared event registry.
func SubscribeToWorkflowEvents(
	nc *nats.Conn,
	onWorkflowStarted func(sharedevents.Event),
) error {

	if nc == nil {
		return fmt.Errorf(
			"recovery: NATS client is required to subscribe",
		)
	}

	if onWorkflowStarted == nil {
		return fmt.Errorf(
			"recovery: workflow event handler is required",
		)
	}

	subject, registered := sharedevents.SubjectForEventType(sharedevents.EventTypeWorkflowStarted)
	if !registered {
		return fmt.Errorf("WorkflowStarted event type is not registered")
	}

	_, err := nc.Subscribe(
		subject,
		func(msg *nats.Msg) {
			var event sharedevents.Event

			decoded, err := sharedevents.Decode(msg.Data)
			if err != nil {
				slog.Error(
					"dropping invalid event",
					"subject", msg.Subject,
					"error", err,
				)
				return
			}

			event = decoded
			if err := sharedevents.Validate(event); err != nil {
				slog.Error("dropping invalid workflow event", "subject", msg.Subject, "error", err)
				return
			}
			if event.EventType != sharedevents.EventTypeWorkflowStarted {
				return
			}

			onWorkflowStarted(event)
		},
	)

	if err != nil {
		return fmt.Errorf("subscribe to %s: %w", subject, err)
	}

	return nil
}

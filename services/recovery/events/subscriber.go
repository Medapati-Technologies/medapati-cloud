package events

import (
	"encoding/json"
	"fmt"
	"strings"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

// WorkflowStartedPayload is the payload Recovery receives from Workflow.
//
// Required fields:
//
//   workflowId
//   incidentId
//   action
//   target
//
// TraceID and CorrelationID are taken from the event envelope.
type WorkflowStartedPayload struct {
	WorkflowID string `json:"workflowId"`
	IncidentID string `json:"incidentId"`
	Action     string `json:"action"`
	Target     string `json:"target"`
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
// The subject is obtained from the shared event registry instead of
// hard-coding a subject name.
func SubscribeToWorkflowEvents(
	nc *sharednats.Client,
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

	subject, registered := sharedevents.SubjectForEventType(
		sharedevents.EventTypeWorkflowStarted,
	)

	if !registered {
		return fmt.Errorf(
			"event type %q is not registered in pkg/events",
			sharedevents.EventTypeWorkflowStarted,
		)
	}

	return nc.Subscribe(
		subject,
		func(event sharedevents.Event) {
			if event.EventType != sharedevents.EventTypeWorkflowStarted {
				return
			}

			onWorkflowStarted(event)
		},
	)
}
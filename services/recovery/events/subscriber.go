package events

import (
	"encoding/json"
	"fmt"
	"strings"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/nats-io/nats.go"
)

const workflowSubject = "events.workflow"

type WorkflowStartedPayload struct {
	WorkflowID string `json:"workflow_id"`
	IncidentID string `json:"incident_id"`
}

func DecodeWorkflowStarted(event sharedevents.Event) (WorkflowStartedPayload, error) {
	if event.EventType != "WorkflowStarted" {
		return WorkflowStartedPayload{}, fmt.Errorf("unexpected event type %q", event.EventType)
	}

	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return WorkflowStartedPayload{}, fmt.Errorf("marshal WorkflowStarted payload: %w", err)
	}

	var data WorkflowStartedPayload
	if err := json.Unmarshal(payload, &data); err != nil {
		return WorkflowStartedPayload{}, fmt.Errorf("decode WorkflowStarted payload: %w", err)
	}
	if strings.TrimSpace(data.WorkflowID) == "" {
		return WorkflowStartedPayload{}, fmt.Errorf("WorkflowStarted payload is missing workflow_id")
	}
	if strings.TrimSpace(data.IncidentID) == "" {
		return WorkflowStartedPayload{}, fmt.Errorf("WorkflowStarted payload is missing incident_id")
	}
	return data, nil
}

func SubscribeToWorkflowEvents(
	connection *nats.Conn,
	onWorkflowStarted func(sharedevents.Event),
) (*nats.Subscription, error) {
	subscription, err := connection.Subscribe(workflowSubject, func(message *nats.Msg) {
		var event sharedevents.Event
		if err := json.Unmarshal(message.Data, &event); err != nil {
			return
		}
		if _, err := DecodeWorkflowStarted(event); err != nil {
			return
		}
		onWorkflowStarted(event)
	})
	if err != nil {
		return nil, fmt.Errorf("subscribe to %s: %w", workflowSubject, err)
	}
	if err := connection.Flush(); err != nil {
		return nil, fmt.Errorf("activate %s subscription: %w", workflowSubject, err)
	}
	if err := connection.LastError(); err != nil {
		return nil, fmt.Errorf("activate %s subscription: %w", workflowSubject, err)
	}
	return subscription, nil
}

package events

import (
	"testing"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func TestDecodeWorkflowStarted(t *testing.T) {
	payload, err := DecodeWorkflowStarted(sharedevents.Event{
		EventType: "WorkflowStarted",
		Payload: map[string]string{
			"workflow_id": "workflow-1",
			"incident_id": "incident-1",
		},
	})
	if err != nil {
		t.Fatalf("DecodeWorkflowStarted returned error: %v", err)
	}
	if payload.WorkflowID != "workflow-1" || payload.IncidentID != "incident-1" {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestDecodeWorkflowStartedRejectsInvalidEvents(t *testing.T) {
	tests := []sharedevents.Event{
		{EventType: "OtherEvent", Payload: map[string]string{}},
		{EventType: "WorkflowStarted", Payload: map[string]string{"incident_id": "incident-1"}},
		{EventType: "WorkflowStarted", Payload: "invalid"},
	}
	for _, event := range tests {
		if _, err := DecodeWorkflowStarted(event); err == nil {
			t.Fatalf("DecodeWorkflowStarted accepted invalid event: %+v", event)
		}
	}
}

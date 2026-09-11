package events

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

func TestBuildRecoveryEventsUsesSharedContract(t *testing.T) {
	recovery := &models.Recovery{
		RecoveryID: "recovery-1",
		WorkflowID: "workflow-1",
		IncidentID: "incident-1",
		Status:     "completed",
	}
	event := buildEvent(recovery, "RecoveryCompleted")
	if event.EventType != "RecoveryCompleted" || event.Source != "recovery-service" {
		t.Fatalf("event = %+v", event)
	}
	if event.CorrelationID != "workflow-1" {
		t.Fatalf("correlation ID = %q", event.CorrelationID)
	}
	payload, ok := event.Payload.(map[string]string)
	if !ok {
		t.Fatalf("payload type = %T", event.Payload)
	}
	if payload["recovery_id"] != "recovery-1" || payload["workflow_id"] != "workflow-1" || payload["incident_id"] != "incident-1" || payload["status"] != "completed" {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestBuildRecoveryEventsPreservesCorrelationID(t *testing.T) {
	recovery := &models.Recovery{
		RecoveryID:    "recovery-1",
		WorkflowID:    "workflow-1",
		CorrelationID: "correlation-1",
	}

	event := buildEvent(recovery, "RecoveryStarted")
	if event.CorrelationID != "correlation-1" {
		t.Fatalf("correlation ID = %q, want correlation-1", event.CorrelationID)
	}
}

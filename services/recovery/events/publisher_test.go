package events

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

func TestPublisher_PublishStarted_RejectsNilRecovery(
	t *testing.T,
) {
	publisher := &Publisher{}

	if err := publisher.PublishStarted(nil); err == nil {
		t.Fatal("expected error for nil recovery")
	}
}

func TestPublisher_PublishCompleted_RejectsNilRecovery(
	t *testing.T,
) {
	publisher := &Publisher{}

	if err := publisher.PublishCompleted(nil, nil); err == nil {
		t.Fatal("expected error for nil recovery")
	}
}

func TestPublisher_PublishStarted_RequiresNATS(
	t *testing.T,
) {
	publisher := &Publisher{}

	recovery := &models.Recovery{
		RecoveryID: "rec-1",
		WorkflowID: "wf-1",
		IncidentID: "inc-1",
		TraceID:    "trace-1",
		Action:     "restart_service",
		Target:     "payments",
		Status:     models.StatusRecovering,
		Attempt:    1,
	}

	if err := publisher.PublishStarted(recovery); err == nil {
		t.Fatal("expected error when NATS connection is missing")
	}
}

func TestPublisher_PublishCompleted_RequiresNATS(
	t *testing.T,
) {
	publisher := &Publisher{}

	recovery := &models.Recovery{
		RecoveryID: "rec-1",
		WorkflowID: "wf-1",
		IncidentID: "inc-1",
		TraceID:    "trace-1",
		Action:     "restart_service",
		Target:     "payments",
		Status:     models.StatusCompleted,
		Attempt:    1,
	}

	if err := publisher.PublishCompleted(recovery, nil); err == nil {
		t.Fatal("expected error when NATS connection is missing")
	}
}
package validator

import (
	"testing"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

func TestRecoveryStartedTracksProgressUntilCompletion(t *testing.T) {
	m := NewManager(storage.NewMemoryStore(), nil, &fakeIncidentState{})
	payload := models.RecoveryPayload{
		RecoveryID: "rec-1", IncidentID: "inc-1", Target: "payments",
		TraceID: "trace-1", Status: "recovering",
	}
	started, err := sharedevents.New(sharedevents.EventTypeRecoveryStarted, "recovery-service", "trace-1", "corr-1", payload)
	if err != nil {
		t.Fatal(err)
	}
	m.handleRecoveryEvent(started)
	progress, found := m.GetByRecoveryID("rec-1")
	if !found || progress.Status != models.StatusInProgress {
		t.Fatalf("expected in_progress after RecoveryStarted, got %+v (found=%t)", progress, found)
	}
	if len(progress.Checks) != 0 {
		t.Fatalf("checks should wait for completion, got %+v", progress.Checks)
	}

	payload.Status = "completed"
	completed, err := sharedevents.New(sharedevents.EventTypeRecoveryCompleted, "recovery-service", "trace-1", "corr-1", payload)
	if err != nil {
		t.Fatal(err)
	}
	m.handleRecoveryEvent(completed)
	result, found := m.GetByRecoveryID("rec-1")
	if !found || result.Status != models.StatusPassed || len(result.Checks) != 4 {
		t.Fatalf("expected success with four checks, got %+v (found=%t)", result, found)
	}

	m.handleRecoveryEvent(started)
	result, _ = m.GetByRecoveryID("rec-1")
	if result.Status != models.StatusPassed {
		t.Fatalf("late RecoveryStarted replaced terminal verdict: %+v", result)
	}
}

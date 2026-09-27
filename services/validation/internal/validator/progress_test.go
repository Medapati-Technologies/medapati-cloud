package validator

import (
	"testing"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

func TestRecoveryStartedIsIgnored(t *testing.T) {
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
	if result, found := m.GetByRecoveryID("rec-1"); found {
		t.Fatalf("RecoveryStarted created a validation result: %+v", result)
	}
}

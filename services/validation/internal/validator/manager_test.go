package validator

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

type fakeIncidentState struct {
	calls []string
	err   error
}

func (f *fakeIncidentState) UpdateState(_ context.Context, incidentID, state string) error {
	f.calls = append(f.calls, incidentID+":"+state)
	return f.err
}

func samplePayload() models.RecoveryPayload {
	return models.RecoveryPayload{
		RecoveryID: "rec-001", IncidentID: "inc-001", Target: "payments",
		TraceID: "trace-1", Status: "completed",
	}
}

func TestRunValidation_RecoveryEventChecks(t *testing.T) {
	cases := []struct {
		name        string
		change      func(*models.RecoveryPayload)
		want        models.ValidationStatus
		failedCheck string
	}{
		{"complete", func(*models.RecoveryPayload) {}, models.StatusPassed, ""},
		{"missing recovery ID", func(p *models.RecoveryPayload) { p.RecoveryID = "" }, models.StatusFailed, "recovery-acknowledged"},
		{"missing incident ID", func(p *models.RecoveryPayload) { p.IncidentID = "" }, models.StatusFailed, "payload-complete"},
		{"missing target", func(p *models.RecoveryPayload) { p.Target = "" }, models.StatusFailed, "payload-complete"},
		{"altered trace", func(p *models.RecoveryPayload) { p.TraceID = "trace-other" }, models.StatusFailed, "trace-propagated"},
		{"missing trace", func(p *models.RecoveryPayload) { p.TraceID = "" }, models.StatusFailed, "trace-propagated"},
		{"failed recovery", func(p *models.RecoveryPayload) { p.Status = "failed"; p.Error = "executor unavailable" }, models.StatusFailed, "recovery-outcome"},
		{"missing status", func(p *models.RecoveryPayload) { p.Status = "" }, models.StatusFailed, "recovery-outcome"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewManager(storage.NewMemoryStore(), nil, &fakeIncidentState{})
			payload := samplePayload()
			tc.change(&payload)
			v, err := m.RunValidation(payload, "trace-1", "")
			if err == nil || !strings.Contains(err.Error(), "NATS is not connected") {
				t.Fatalf("expected publish failure, got %v", err)
			}
			if v.Status != tc.want {
				t.Fatalf("got %q, want %q: %s", v.Status, tc.want, v.Message)
			}
			if len(v.Checks) != 4 {
				t.Fatalf("got %d checks, want 4", len(v.Checks))
			}
			if tc.failedCheck != "" {
				found := false
				for _, check := range v.Checks {
					if check.Name == tc.failedCheck && !check.Passed {
						found = true
					}
				}
				if !found {
					t.Errorf("expected failed %q check: %+v", tc.failedCheck, v.Checks)
				}
			}
			if _, ok := m.GetValidation(v.TraceID); !ok {
				t.Error("validation was not persisted")
			}
		})
	}
}

func TestSubscribe_RequiresNATS(t *testing.T) {
	m := NewManager(storage.NewMemoryStore(), nil, &fakeIncidentState{})
	if err := m.Subscribe(); err == nil || !strings.Contains(err.Error(), "NATS is not connected") {
		t.Fatalf("expected subscription failure, got %v", err)
	}
}

func TestRunValidation_ValidatesIncidentOnlyAfterFourChecksPass(t *testing.T) {
	state := &fakeIncidentState{}
	m := NewManager(storage.NewMemoryStore(), nil, state)
	validation, err := m.RunValidation(samplePayload(), "trace-1", "")
	if validation == nil || validation.Status != models.StatusPassed {
		t.Fatalf("expected successful report validation, got %+v", validation)
	}
	if len(state.calls) != 1 || state.calls[0] != "inc-001:VALIDATED" {
		t.Fatalf("expected one VALIDATED request before publishing, got %v", state.calls)
	}
	if err == nil || !strings.Contains(err.Error(), "NATS is not connected") {
		t.Fatalf("expected later publish error, got %v", err)
	}

	state.calls = nil
	failed := samplePayload()
	failed.Status = "failed"
	validation, _ = m.RunValidation(failed, "trace-2", "")
	if validation.Status != models.StatusFailed || len(state.calls) != 0 {
		t.Fatalf("failed validation must not resolve the incident: %+v, calls=%v", validation, state.calls)
	}
}

func TestRunValidation_UsesRecoveryTargetAsServiceName(t *testing.T) {
	state := &fakeIncidentState{}
	m := NewManager(storage.NewMemoryStore(), nil, state)
	payload := samplePayload()
	payload.Target = "payments"
	validation, err := m.RunValidation(payload, "trace-1", "")
	if validation == nil || validation.Status != models.StatusPassed || validation.ServiceName != "payments" {
		t.Fatalf("expected target-based success for payments, got %+v", validation)
	}
	if len(state.calls) != 1 || state.calls[0] != "inc-001:VALIDATED" {
		t.Fatalf("expected Incident update after four checks, got %v", state.calls)
	}
	if err == nil || !strings.Contains(err.Error(), "NATS is not connected") {
		t.Fatalf("expected later publish error, got %v", err)
	}
}

func TestRunValidation_IncidentRejectionStopsCompletionEvent(t *testing.T) {
	state := &fakeIncidentState{err: errors.New("invalid transition")}
	m := NewManager(storage.NewMemoryStore(), nil, state)
	validation, err := m.RunValidation(samplePayload(), "trace-1", "")
	if validation == nil || err == nil || !strings.Contains(err.Error(), "invalid transition") {
		t.Fatalf("expected saved validation and Incident rejection, got %+v, %v", validation, err)
	}
	if strings.Contains(err.Error(), "NATS is not connected") {
		t.Fatalf("published before Incident accepted VALIDATED: %v", err)
	}
}

func TestRunValidation_NoIncidentContractStopsCompletionEvent(t *testing.T) {
	m := NewManager(storage.NewMemoryStore(), nil, nil)
	validation, err := m.RunValidation(samplePayload(), "trace-1", "")
	if validation == nil || validation.Status != models.StatusPassed {
		t.Fatalf("expected saved successful validation, got %+v", validation)
	}
	if err == nil || !strings.Contains(err.Error(), "Incident Service URL is not configured") {
		t.Fatalf("expected missing Incident contract to stop publication, got %v", err)
	}
	if strings.Contains(err.Error(), "NATS is not connected") {
		t.Fatalf("published without an Incident state update: %v", err)
	}
}

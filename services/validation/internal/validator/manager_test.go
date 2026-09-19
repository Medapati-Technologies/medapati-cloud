package validator

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

func samplePayload() models.RecoveryPayload {
	return models.RecoveryPayload{
		RecoveryID: "rec-001", IncidentID: "inc-001", ServiceName: "payments",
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
		{"missing service name", func(p *models.RecoveryPayload) { p.ServiceName = "" }, models.StatusFailed, "payload-complete"},
		{"altered trace", func(p *models.RecoveryPayload) { p.TraceID = "trace-other" }, models.StatusFailed, "trace-propagated"},
		{"missing trace", func(p *models.RecoveryPayload) { p.TraceID = "" }, models.StatusFailed, "trace-propagated"},
		{"failed recovery", func(p *models.RecoveryPayload) { p.Status = "failed"; p.Error = "executor unavailable" }, models.StatusFailed, "recovery-outcome"},
		{"missing status", func(p *models.RecoveryPayload) { p.Status = "" }, models.StatusFailed, "recovery-outcome"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewManager(storage.NewMemoryStore(), nil)
			payload := samplePayload()
			tc.change(&payload)
			v, err := m.RunValidation(payload, "trace-1", "")
			if err != nil {
				t.Fatal(err)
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

package validator

import (
	"errors"
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

// newTestManager builds a Manager with the health probe stubbed.
func newTestManager(urls map[string]string, probeErr error) *Manager {
	return &Manager{
		store:      storage.NewMemoryStore(),
		nc:         nil,
		healthURLs: urls,
		probe:      func(string) error { return probeErr },
	}
}

func samplePayload() models.RecoveryPayload {
	return models.RecoveryPayload{
		RecoveryID:  "rec-001",
		IncidentID:  "inc-001",
		ServiceName: "user-service",
		InitiatedBy: "tester",
		RequestID:   "req-001",
	}
}

func TestRunValidation_PassesWhenServiceHealthy(t *testing.T) {
	m := newTestManager(map[string]string{"user-service": "http://user-service:8080/health"}, nil)

	v, err := m.RunValidation(samplePayload(), "trace-1", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Status != models.StatusPassed {
		t.Errorf("expected %v, got %v (%s)", models.StatusPassed, v.Status, v.Message)
	}
	if v.RecoveryID != "rec-001" {
		t.Errorf("expected recovery ID rec-001, got %s", v.RecoveryID)
	}
}

// A recovery whose service is still down must not pass.
func TestRunValidation_FailsWhenServiceStillDown(t *testing.T) {
	m := newTestManager(
		map[string]string{"user-service": "http://user-service:8080/health"},
		errors.New("connection refused"),
	)

	v, err := m.RunValidation(samplePayload(), "trace-1", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Status != models.StatusFailed {
		t.Fatalf("expected %v, got %v", models.StatusFailed, v.Status)
	}
	if v.Message == "" {
		t.Error("expected the failure message to say what went wrong")
	}
}

// A check that cannot be performed must fail, never pass by default.
func TestRunValidation_FailsWhenServiceUnknown(t *testing.T) {
	m := newTestManager(map[string]string{}, nil)

	v, err := m.RunValidation(samplePayload(), "trace-1", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Status != models.StatusFailed {
		t.Errorf("unconfigured service should FAIL, got %v", v.Status)
	}
}

func TestRunValidation_FailsWhenNoServiceName(t *testing.T) {
	m := newTestManager(map[string]string{"user-service": "http://x/health"}, nil)

	p := samplePayload()
	p.ServiceName = ""

	v, err := m.RunValidation(p, "trace-1", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Status != models.StatusFailed {
		t.Errorf("missing serviceName should FAIL, got %v", v.Status)
	}
}

func TestRunValidation_PersistsResult(t *testing.T) {
	m := newTestManager(map[string]string{"user-service": "http://x/health"}, nil)

	v, err := m.RunValidation(samplePayload(), "trace-1", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := m.GetValidation(v.ValidationID); !ok {
		t.Error("validation was not persisted")
	}
}

func TestHealthURLsFromEnv_ParsesPairs(t *testing.T) {
	t.Setenv("VALIDATION_HEALTH_URLS", "impact=http://impact:8086/health, workflow=http://workflow:8087/health")

	got := healthURLsFromEnv()
	if got["impact"] != "http://impact:8086/health" {
		t.Errorf("impact URL wrong: %q", got["impact"])
	}
	if got["workflow"] != "http://workflow:8087/health" {
		t.Errorf("workflow URL wrong: %q", got["workflow"])
	}
}

func TestHealthURLsFromEnv_EmptyIsEmpty(t *testing.T) {
	t.Setenv("VALIDATION_HEALTH_URLS", "")
	if len(healthURLsFromEnv()) != 0 {
		t.Error("expected no URLs")
	}
}

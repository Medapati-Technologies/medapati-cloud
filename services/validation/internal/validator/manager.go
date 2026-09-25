package validator

import (
	"context"
	"fmt"
	"strings"
	"time"

	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/incident"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

type Manager struct {
	store         storage.Storage
	nc            *sharednats.Client
	incidentState IncidentStateUpdater
}

type IncidentStateUpdater interface {
	UpdateState(context.Context, string, string) error
}

func NewManager(store storage.Storage, nc *sharednats.Client, incidentState IncidentStateUpdater) *Manager {
	return &Manager{store: store, nc: nc, incidentState: incidentState}
}

// RunValidation runs the check suite, persists the result, and publishes the verdict.
func (m *Manager) RunValidation(payload models.RecoveryPayload, traceID, correlationID string) (*models.Validation, error) {
	// TraceID identifies the record. Only simulation-service may originate one,
	// so a validation without it cannot be stored or published.
	if traceID == "" {
		return nil, ErrMissingTraceID
	}

	checks := runChecks(payload, traceID)

	status := VerifyRecoveryOutcome(checks)
	serviceName := strings.TrimSpace(payload.Target)
	message := summarize(serviceName, status, checks)

	validation := &models.Validation{
		TraceID:     traceID,
		RecoveryID:  payload.RecoveryID,
		IncidentID:  payload.IncidentID,
		ServiceName: serviceName,
		Status:      status,
		Checks:      checks,
		Message:     message,
		ValidatedAt: time.Now().UTC(),
		InitiatedBy: payload.InitiatedBy,
		RequestID:   payload.RequestID,
	}

	if err := m.store.Save(validation); err != nil {
		return nil, err
	}

	// Charlie team's contract requires the state change before the completion
	// event. Under the agreed workflow policy, 4/4 report checks permit this
	// transition; they do not prove the client service is healthy.
	if status == models.StatusPassed {
		if m.incidentState == nil {
			return validation, fmt.Errorf("validate incident %s: Incident Service URL is not configured", payload.IncidentID)
		}
		if err := m.incidentState.UpdateState(context.Background(), payload.IncidentID, incident.StateValidated); err != nil {
			return validation, fmt.Errorf("validate incident %s: %w", payload.IncidentID, err)
		}
	}

	if err := m.publishValidationCompleted(validation, correlationID); err != nil {
		return validation, err
	}

	return validation, nil
}

// summarize builds the one-line verdict shown in the UI and the logs:
// "payments failed validation - 3 of 4 checks passed; recovery-outcome: failed".
func summarize(serviceName string, status models.ValidationStatus, checks []models.CheckResult) string {
	if serviceName == "" {
		serviceName = "unknown service"
	}

	passed := 0
	failures := make([]string, 0, len(checks))
	for _, c := range checks {
		if c.Passed {
			passed++
			continue
		}
		reason := c.Message
		if reason == "" {
			reason = "no reason given"
		}
		failures = append(failures, c.Name+": "+reason)
	}

	verdict := "failed"
	if status == models.StatusPassed {
		verdict = "passed"
	}
	summary := fmt.Sprintf("%s %s validation - %d of %d checks passed",
		serviceName, verdict, passed, len(checks))

	if len(failures) > 0 {
		summary += "; " + strings.Join(failures, "; ")
	}
	return summary
}

func (m *Manager) GetValidation(id string) (*models.Validation, bool) {
	return m.store.Get(id)
}

func (m *Manager) ListValidations() []*models.Validation {
	return m.store.GetAll()
}

func (m *Manager) GetByRecoveryID(recoveryID string) (*models.Validation, bool) {
	return m.store.GetByRecoveryID(recoveryID)
}

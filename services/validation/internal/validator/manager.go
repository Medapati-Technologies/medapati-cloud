package validator

import (
	"fmt"
	"strings"
	"time"

	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

type Manager struct {
	store storage.Storage
	nc    *sharednats.Client
}

func NewManager(store storage.Storage, nc *sharednats.Client) *Manager {
	return &Manager{store: store, nc: nc}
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
	message := summarize(payload.ServiceName, status, checks)

	validation := &models.Validation{
		TraceID:     traceID,
		RecoveryID:  payload.RecoveryID,
		IncidentID:  payload.IncidentID,
		ServiceName: payload.ServiceName,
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

	m.publishValidationCompleted(validation, correlationID)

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

	summary := fmt.Sprintf("%s %s validation - %d of %d checks passed",
		serviceName, status, passed, len(checks))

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

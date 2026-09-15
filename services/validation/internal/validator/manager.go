package validator

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

type Manager struct {
	store storage.Storage
	nc    *sharednats.Client

	// healthURLs maps a service name to its /health URL, from VALIDATION_HEALTH_URLS.
	healthURLs map[string]string

	// probe performs one health request; swappable so tests can drive failures.
	probe func(url string) error
}

func NewManager(store storage.Storage, nc *sharednats.Client) *Manager {
	client := &http.Client{Timeout: healthProbeTimeout}
	return &Manager{
		store:      store,
		nc:         nc,
		healthURLs: healthURLsFromEnv(),
		probe: func(url string) error {
			return probeHealth(client, url)
		},
	}
}

// Subscribe consumes RecoveryStarted / RecoveryCompleted from recovery-service.
func (m *Manager) Subscribe() error {
	return m.nc.Subscribe(sharedevents.SubjectRecoveryCompleted, m.handleRecoveryEvent)
}

func (m *Manager) handleRecoveryEvent(evt sharedevents.Event) {
	switch evt.EventType {
	case sharedevents.EventTypeRecoveryStarted:
		log.Println("ℹ️ Recovery started, awaiting completion before validating:", evt.CorrelationID)
		return

	case sharedevents.EventTypeRecoveryCompleted:
		var payload models.RecoveryPayload
		if err := json.Unmarshal(evt.Payload, &payload); err != nil {
			log.Println("❌ Failed to decode RecoveryCompleted payload:", err)
			return
		}

		// TraceID passes through unchanged; this service never mints one.
		if _, err := m.RunValidation(payload, evt.TraceID, evt.CorrelationID); err != nil {
			log.Println("❌ Validation run failed for recovery", payload.RecoveryID, ":", err)
		}

	default:
		// Not an event type this service acts on — ignore.
	}
}

// RunValidation runs the check suite, persists the result, and publishes the verdict.
func (m *Manager) RunValidation(payload models.RecoveryPayload, traceID, correlationID string) (*models.Validation, error) {

	checks := m.runChecks(payload)

	// EvaluateValidation is the intended evaluator; telemetry is not integrated yet.
	status := VerifyRecoveryOutcome(checks)

	message := "all validation checks passed (health only; telemetry not yet integrated)"
	if status == models.StatusFailed {
		message = "one or more validation checks failed"
		for _, c := range checks {
			if !c.Passed {
				message = c.Message
				break
			}
		}
	}

	validation := &models.Validation{
		ValidationID: "val-" + uuid.New().String(),
		RecoveryID:   payload.RecoveryID,
		IncidentID:   payload.IncidentID,
		ServiceName:  payload.ServiceName,
		Status:       status,
		Checks:       checks,
		Message:      message,
		ValidatedAt:  time.Now().UTC(),
		InitiatedBy:  payload.InitiatedBy,
		RequestID:    payload.RequestID,
	}

	if err := m.store.Save(validation); err != nil {
		return nil, err
	}

	m.publishValidationCompleted(validation, traceID, correlationID)

	return validation, nil
}

func (m *Manager) publishValidationCompleted(v *models.Validation, traceID, correlationID string) {
	if m.nc == nil {
		log.Println("⚠️ NATS not connected — skipping ValidationCompleted publish for", v.ValidationID)
		return
	}

	// Core Team ruling: only simulation-service may originate a TraceID.
	if traceID == "" {
		log.Println("❌ No upstream TraceID — validation", v.ValidationID,
			"persisted but NOT published. Per the Core Team ruling only",
			"simulation-service may generate a TraceID; this service propagates only.")
		return
	}

	checks := v.Checks
	if checks == nil {
		checks = []models.CheckResult{}
	}

	event, err := sharedevents.New(
		sharedevents.EventTypeValidationCompleted,
		models.ValidationSource,
		traceID,
		correlationID,
		models.ValidationPayload{
			ValidationID: v.ValidationID,
			RecoveryID:   v.RecoveryID,
			IncidentID:   v.IncidentID,
			ServiceName:  v.ServiceName,
			Status:       string(v.Status),
			Checks:       checks,
			Message:      v.Message,
			RequestID:    v.RequestID,
		},
	)
	if err != nil {
		log.Println("❌ Failed to build ValidationCompleted event:", err)
		return
	}

	// pkg/nats.Publish validates and encodes the event itself.
	if err := m.nc.Publish(sharedevents.SubjectValidationCompleted, event); err != nil {
		log.Println("❌ Failed to publish ValidationCompleted:", err)
		return
	}

	log.Println("📤 Published ValidationCompleted on", sharedevents.SubjectValidationCompleted,
		"for validation", v.ValidationID, "(status:", v.Status, ")")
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

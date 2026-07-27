package validator

import (
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	natslib "github.com/nats-io/nats.go"

	"medapati-cloud/internal/models"
	"medapati-cloud/internal/storage"
	sharedevents "medapati-cloud/pkg/events"
)

type Manager struct {
	store storage.Storage
	nc    *natslib.Conn
}

func NewManager(store storage.Storage, nc *natslib.Conn) *Manager {
	return &Manager{
		store: store,
		nc:    nc,
	}
}

// Subscribe wires up this service's event consumer: RecoveryStarted /
// RecoveryCompleted on the "events.recovery" subject (see the shared
// keywords/contracts reference, sections 2/3).
func (m *Manager) Subscribe() (*natslib.Subscription, error) {
	return m.nc.Subscribe(models.RecoverySubject, m.handleRecoveryEvent)
}

// wireEvent mirrors the wire shape of the shared pkg/events.Event struct
// (identical field names, no json tags — see that file) but decodes
// Payload as raw bytes so it can be unmarshaled into a concrete payload
// type once we know the EventType.
type wireEvent struct {
	EventID       string
	EventType     string
	Source        string
	CorrelationID string
	Timestamp     time.Time
	Payload       json.RawMessage
}

func (m *Manager) handleRecoveryEvent(msg *natslib.Msg) {
	var evt wireEvent
	if err := json.Unmarshal(msg.Data, &evt); err != nil {
		log.Println("❌ Failed to decode event on", models.RecoverySubject, ":", err)
		return
	}

	switch evt.EventType {
	case models.RecoveryStartedEventType:
		log.Println("ℹ️ Recovery started, awaiting completion before validating:", evt.CorrelationID)
		return

	case models.RecoveryCompletedEventType:
		var payload models.RecoveryPayload
		if err := json.Unmarshal(evt.Payload, &payload); err != nil {
			log.Println("❌ Failed to decode RecoveryCompleted payload:", err)
			return
		}

		if _, err := m.RunValidation(payload, evt.CorrelationID); err != nil {
			log.Println("❌ Validation run failed for recovery", payload.RecoveryID, ":", err)
		}

	default:
		// Not an event type this service acts on — ignore.
	}
}

// RunValidation executes the check suite for a recovery, persists the
// result, and publishes ValidationCompleted. correlationID should be
// propagated from the triggering event so Replay can link the chain;
// pass "" to have one generated (e.g. for manually-triggered validations).
func (m *Manager) RunValidation(payload models.RecoveryPayload, correlationID string) (*models.Validation, error) {

	checks := runChecks(payload)

	status := models.StatusPassed
	message := "all validation checks passed"
	for _, c := range checks {
		if !c.Passed {
			status = models.StatusFailed
			message = "one or more validation checks failed"
			break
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

	m.publishValidationCompleted(validation, correlationID)

	return validation, nil
}

// runChecks executes the configured check suite.
//
// NOTE: intentionally minimal for the foundational implementation — it
// exists so the service has a real, working end-to-end path. Real
// health/connectivity checks against the recovered service land in a
// later sprint.
func runChecks(payload models.RecoveryPayload) []models.CheckResult {
	return []models.CheckResult{
		{Name: "recovery-acknowledged", Passed: true, Message: "recovery event received"},
		{Name: "health-endpoint", Passed: true, Message: "check passed (placeholder implementation)"},
	}
}

func (m *Manager) publishValidationCompleted(v *models.Validation, correlationID string) {
	if m.nc == nil {
		log.Println("⚠️ NATS not connected — skipping", models.ValidationEventType, "publish for", v.ValidationID)
		return
	}

	if correlationID == "" {
		correlationID = "corr-" + uuid.New().String()
	}

	checks := v.Checks
	if checks == nil {
		checks = []models.CheckResult{}
	}

	event := sharedevents.Event{
		EventID:       "evt-" + uuid.New().String(),
		EventType:     models.ValidationEventType,
		Source:        models.ValidationSource,
		CorrelationID: correlationID,
		Timestamp:     time.Now().UTC(),
		Payload: models.ValidationPayload{
			ValidationID: v.ValidationID,
			RecoveryID:   v.RecoveryID,
			IncidentID:   v.IncidentID,
			ServiceName:  v.ServiceName,
			Status:       string(v.Status),
			Checks:       checks,
			Message:      v.Message,
			RequestID:    v.RequestID,
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		log.Println("❌ Failed to marshal", models.ValidationEventType, "event:", err)
		return
	}

	if err := m.nc.Publish(models.ValidationSubject, data); err != nil {
		log.Println("❌ Failed to publish", models.ValidationEventType, ":", err)
		return
	}

	log.Println("📤 Published", models.ValidationEventType, "on", models.ValidationSubject, "for validation", v.ValidationID, "(status:", v.Status, ")")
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

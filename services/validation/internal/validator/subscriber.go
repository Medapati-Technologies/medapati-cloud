package validator

import (
	"encoding/json"
	"errors"
	"log"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

// Subscribe consumes RecoveryStarted / RecoveryCompleted from recovery-service.
func (m *Manager) Subscribe() error {
	if m.nc == nil || !m.nc.IsConnected() {
		return errors.New("NATS is not connected")
	}
	return m.nc.Subscribe(sharedevents.SubjectRecoveryCompleted, m.handleRecoveryEvent)
}

func (m *Manager) handleRecoveryEvent(evt sharedevents.Event) {
	switch evt.EventType {
	case sharedevents.EventTypeRecoveryStarted:
		var payload models.RecoveryPayload
		if err := json.Unmarshal(evt.Payload, &payload); err != nil {
			log.Println("Failed to decode RecoveryStarted payload:", err)
			return
		}
		if err := m.MarkInProgress(payload, evt.TraceID); err != nil {
			log.Println("Failed to record validation in progress for recovery", payload.RecoveryID, ":", err)
		}
		return

	case sharedevents.EventTypeRecoveryCompleted:
		var payload models.RecoveryPayload
		if err := json.Unmarshal(evt.Payload, &payload); err != nil {
			log.Println("Failed to decode RecoveryCompleted payload:", err)
			return
		}
		// TraceID passes through unchanged; this service never mints one.
		if _, err := m.RunValidation(payload, evt.TraceID, evt.CorrelationID); err != nil {
			log.Println("Validation run failed for recovery", payload.RecoveryID, ":", err)
		}

	default:
		// Not an event type this service acts on — ignore.
	}
}

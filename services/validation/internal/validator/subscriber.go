package validator

import (
	"encoding/json"
	"errors"
	"log"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

// Subscribe consumes Recovery lifecycle events from recovery-service.
func (m *Manager) Subscribe() error {
	if m.nc == nil {
		return errors.New("NATS is not connected")
	}
	return m.nc.Subscribe(sharedevents.SubjectRecoveryCompleted, m.handleRecoveryEvent)
}

func (m *Manager) handleRecoveryEvent(evt sharedevents.Event) {
	if evt.EventType != sharedevents.EventTypeRecoveryCompleted {
		return
	}

	var payload models.RecoveryPayload
	if err := json.Unmarshal(evt.Payload, &payload); err != nil {
		log.Println("Failed to decode RecoveryCompleted payload:", err)
		return
	}
	// TraceID and CorrelationID pass through unchanged.
	if _, err := m.RunValidation(payload, evt.TraceID, evt.CorrelationID); err != nil {
		log.Println("Validation run failed for recovery", payload.RecoveryID, ":", err)
	}
}

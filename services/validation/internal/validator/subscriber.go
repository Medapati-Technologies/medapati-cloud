package validator

import (
	"bytes"
	"encoding/json"
	"log"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

// Subscribe consumes RecoveryStarted / RecoveryCompleted from recovery-service.
func (m *Manager) Subscribe() error {
	return m.nc.Subscribe(sharedevents.SubjectRecoveryCompleted, m.handleRecoveryEvent)
}

func (m *Manager) handleRecoveryEvent(evt sharedevents.Event) {
	switch evt.EventType {
	case sharedevents.EventTypeRecoveryStarted:
		log.Println("Recovery started, awaiting completion before validating:", evt.CorrelationID)
		return

	case sharedevents.EventTypeRecoveryCompleted:
		var payload models.RecoveryPayload
		if err := json.Unmarshal(evt.Payload, &payload); err != nil {
			log.Println("Failed to decode RecoveryCompleted payload:", err)
			return
		}
		var formatted bytes.Buffer
		_ = json.Indent(&formatted, evt.Payload, "", "  ")
		log.Printf("RecoveryCompleted payload:\n%s", formatted.String())

		// TraceID passes through unchanged; this service never mints one.
		if _, err := m.RunValidation(payload, evt.TraceID, evt.CorrelationID); err != nil {
			log.Println("Validation run failed for recovery", payload.RecoveryID, ":", err)
		}

	default:
		// Not an event type this service acts on — ignore.
	}
}

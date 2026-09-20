package validator

import (
	"encoding/json"
	"fmt"
	"log"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

func (m *Manager) publishValidationCompleted(v *models.Validation, correlationID string) error {
	if m.nc == nil || !m.nc.IsConnected() {
		return fmt.Errorf("publish ValidationCompleted for trace %s: NATS is not connected", v.TraceID)
	}

	checks := v.Checks
	if checks == nil {
		checks = []models.CheckResult{}
	}

	event, err := sharedevents.New(
		sharedevents.EventTypeValidationCompleted,
		models.ValidationSource,
		v.TraceID,
		correlationID,
		models.ValidationPayload{
			RecoveryID:       v.RecoveryID,
			IncidentID:       v.IncidentID,
			ServiceName:      v.ServiceName,
			ValidationStatus: string(v.Status),
			Checks:           checks,
			Message:          v.Message,
			RequestID:        v.RequestID,
		},
	)
	if err != nil {
		return fmt.Errorf("build ValidationCompleted for trace %s: %w", v.TraceID, err)
	}

	if err := m.nc.Publish(sharedevents.SubjectValidationCompleted, event); err != nil {
		return fmt.Errorf("publish ValidationCompleted for trace %s: %w", v.TraceID, err)
	}

	formatted, err := json.MarshalIndent(event, "", "  ")
	if err != nil {
		log.Printf("ValidationCompleted published to %s (recoveryId=%s): %s", sharedevents.SubjectValidationCompleted, v.RecoveryID, v.Message)
		return nil
	}
	log.Printf("ValidationCompleted published to %s:\n%s", sharedevents.SubjectValidationCompleted, formatted)
	return nil
}

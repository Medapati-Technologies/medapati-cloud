package validator

import (
	"log"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

func (m *Manager) publishValidationCompleted(v *models.Validation, correlationID string) {
	if m.nc == nil {
		log.Println("NATS not connected - skipping ValidationCompleted publish for trace", v.TraceID)
		return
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
			RecoveryID:  v.RecoveryID,
			IncidentID:  v.IncidentID,
			ServiceName: v.ServiceName,
			Status:      string(v.Status),
			Checks:      checks,
			Message:     v.Message,
			RequestID:   v.RequestID,
		},
	)
	if err != nil {
		log.Println("Failed to build ValidationCompleted event:", err)
		return
	}

	if err := m.nc.Publish(sharedevents.SubjectValidationCompleted, event); err != nil {
		log.Println("Failed to publish ValidationCompleted:", err)
		return
	}

	log.Printf("Validation result published (recoveryId=%s): %s", v.RecoveryID, v.Message)
}

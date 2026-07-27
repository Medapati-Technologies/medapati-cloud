package services

import (
	"time"

	"github.com/nats-io/nats.go"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	recoveryevents "github.com/medapati-cloud/medapati-cloud/services/recovery/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/repository"
)

type RecoveryService struct {
	Repo *repository.RecoveryRepository
	NC   *nats.Conn
}

func NewRecoveryService(repo *repository.RecoveryRepository, nc *nats.Conn) *RecoveryService {
	return &RecoveryService{Repo: repo, NC: nc}
}

func (s *RecoveryService) HandleWorkflowStarted(evt sharedevents.Event) {
	recoveryID := "rec-" + randomSuffix()

	rec := models.Recovery{
		RecoveryID:    recoveryID,
		CorrelationID: evt.CorrelationID,
		Strategy:      "restart",
		Status:        "in_progress",
		StartedAt:     time.Now().UTC(),
	}

	if err := s.Repo.CreateRecovery(rec); err != nil {
		return
	}

	recoveryevents.PublishRecoveryStarted(s.NC, evt.CorrelationID, recoveryID, evt.Source)

	// Simulated recovery action for now — real restart/rollback logic comes later
	s.Repo.UpdateStatus(recoveryID, "completed")

	recoveryevents.PublishRecoveryCompleted(s.NC, evt.CorrelationID, recoveryID, evt.Source, "completed")
}

func (s *RecoveryService) StartRecoveryManually(incidentID string, serviceName string, strategy string) (string, error) {
	recoveryID := "rec-" + randomSuffix()

	rec := models.Recovery{
    RecoveryID:    recoveryID,
    IncidentID:    incidentID,
    ServiceName:   serviceName,
    Strategy:      strategy,
    Status:        "in_progress",
    StartedAt:     time.Now().UTC(),
}

	if err := s.Repo.CreateRecovery(rec); err != nil {
		return "", err
	}

	recoveryevents.PublishRecoveryStarted(s.NC, incidentID, recoveryID, serviceName)

	// Simulated recovery action for now — real restart/rollback logic comes later
	s.Repo.UpdateStatus(recoveryID, "completed")

	recoveryevents.PublishRecoveryCompleted(s.NC, incidentID, recoveryID, serviceName, "completed")

	return recoveryID, nil
}
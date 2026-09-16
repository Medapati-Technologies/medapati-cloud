package services

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	recoveryevents "github.com/medapati-cloud/medapati-cloud/services/recovery/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

var ErrInvalidInput = errors.New("invalid recovery input")

type RecoveryRepository interface {
	Create(recovery *models.Recovery) error
	Complete(recovery *models.Recovery) error
	GetByID(id string) (*models.Recovery, error)
	GetHistory() ([]*models.Recovery, error)
}

type RecoveryEventPublisher interface {
	PublishStarted(recovery *models.Recovery) error
	PublishCompleted(recovery *models.Recovery) error
}

type RecoveryExecutor interface {
	Execute(plan RecoveryPlan) error
}

type RecoveryService struct {
	repository RecoveryRepository
	publisher  RecoveryEventPublisher
	executor   RecoveryExecutor
	eventMu    sync.Mutex
}

type RecoveryPlan struct {
	WorkflowID    string
	IncidentID    string
	CorrelationID string
}

func NewRecoveryService(repository RecoveryRepository, publishers ...RecoveryEventPublisher) *RecoveryService {
	service := &RecoveryService{
		repository: repository,
	}
	if len(publishers) > 0 {
		service.publisher = publishers[0]
		if commandPublisher, ok := publishers[0].(RecoveryCommandPublisher); ok {
			service.executor = NewRecoveryExecutor(commandPublisher, nil)
		}
	}
	if service.executor == nil {
		service.executor = NewRecoveryExecutor(nil, nil)
	}
	return service
}

func NewRecoveryServiceWithExecutor(
	repository RecoveryRepository,
	executor RecoveryExecutor,
	publisher RecoveryEventPublisher,
) *RecoveryService {
	service := NewRecoveryService(repository, publisher)
	if executor != nil {
		service.executor = executor
	}
	return service
}

func (s *RecoveryService) HandleWorkflowStarted(event sharedevents.Event) error {
	plan, err := s.GenerateRecoveryPlan(event)
	if err != nil {
		return err
	}

	s.eventMu.Lock()
	defer s.eventMu.Unlock()

	recoveries, err := s.repository.GetHistory()
	if err != nil {
		return fmt.Errorf("check existing recoveries: %w", err)
	}
	for _, recovery := range recoveries {
		if recovery.WorkflowID == plan.WorkflowID && recovery.IncidentID == plan.IncidentID {
			return nil
		}
	}

	recovery, err := s.startRecovery(plan.WorkflowID, plan.IncidentID, plan.CorrelationID)
	if err != nil {
		return err
	}
	if err := s.ExecuteRecovery(plan); err != nil {
		recovery.Status = "failed"
		recovery.Error = err.Error()
		if completeErr := s.CompleteRecovery(recovery); completeErr != nil {
			return fmt.Errorf("complete failed recovery: %w", completeErr)
		}
		return fmt.Errorf("execute recovery: %w", err)
	}
	recovery.Status = "completed"
	return s.CompleteRecovery(recovery)
}

func (s *RecoveryService) GenerateRecoveryPlan(event sharedevents.Event) (RecoveryPlan, error) {
	payload, err := recoveryevents.DecodeWorkflowStarted(event)
	if err != nil {
		return RecoveryPlan{}, err
	}
	return RecoveryPlan{
		WorkflowID:    payload.WorkflowID,
		IncidentID:    payload.IncidentID,
		CorrelationID: event.CorrelationID,
	}, nil
}

func (s *RecoveryService) ExecuteRecovery(plan RecoveryPlan) error {
	if err := validateRequired("workflow ID", plan.WorkflowID); err != nil {
		return err
	}
	if err := validateRequired("incident ID", plan.IncidentID); err != nil {
		return err
	}
	return s.executor.Execute(plan)
}

func (s *RecoveryService) StartRecovery(
	workflowID string,
	incidentID string,
) (*models.Recovery, error) {
	return s.startRecovery(workflowID, incidentID, "")
}

func (s *RecoveryService) startRecovery(
	workflowID string,
	incidentID string,
	correlationID string,
) (*models.Recovery, error) {
	if err := validateRequired("workflow ID", workflowID); err != nil {
		return nil, err
	}
	if err := validateRequired("incident ID", incidentID); err != nil {
		return nil, err
	}

	recovery := &models.Recovery{
		RecoveryID:    generateRecoveryID(),
		WorkflowID:    workflowID,
		IncidentID:    incidentID,
		CorrelationID: correlationID,
		Status:        "recovering",
		StartedAt:     time.Now().UTC(),
	}

	if err := s.repository.Create(recovery); err != nil {
		return nil, fmt.Errorf("create recovery: %w", err)
	}
	if s.publisher != nil {
		if err := s.publisher.PublishStarted(recovery); err != nil {
			return nil, fmt.Errorf("publish recovery started: %w", err)
		}
	}

	return recovery, nil
}

func (s *RecoveryService) CompleteRecovery(recovery *models.Recovery) error {
	if recovery == nil {
		return errors.New("recovery is required")
	}
	if err := validateRequired("recovery ID", recovery.RecoveryID); err != nil {
		return err
	}
	if recovery.Status != "completed" && recovery.Status != "failed" {
		return fmt.Errorf("%w: recovery status must be completed or failed", ErrInvalidInput)
	}
	if recovery.CompletedAt == nil {
		completedAt := time.Now().UTC()
		recovery.CompletedAt = &completedAt
	}

	if err := s.repository.Complete(recovery); err != nil {
		return fmt.Errorf("complete recovery %q: %w", recovery.RecoveryID, err)
	}
	if s.publisher != nil {
		if err := s.publisher.PublishCompleted(recovery); err != nil {
			return fmt.Errorf("publish recovery completed: %w", err)
		}
	}

	return nil
}

func (s *RecoveryService) GetRecovery(id string) (*models.Recovery, error) {
	if err := validateRequired("recovery ID", id); err != nil {
		return nil, err
	}

	recovery, err := s.repository.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("get recovery %q: %w", id, err)
	}
	if recovery == nil {
		return nil, fmt.Errorf("get recovery %q: repository returned nil recovery", id)
	}

	return recovery, nil
}

func (s *RecoveryService) ListRecoveries() ([]*models.Recovery, error) {
	recoveries, err := s.repository.GetHistory()
	if err != nil {
		return nil, fmt.Errorf("list recoveries: %w", err)
	}
	return recoveries, nil
}

func validateRequired(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s is required", ErrInvalidInput, name)
	}
	return nil
}

func generateRecoveryID() string {
	return fmt.Sprintf("rec-%d", time.Now().UnixNano())
}

package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"

	recoveryevents "github.com/medapati-cloud/medapati-cloud/services/recovery/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

var ErrInvalidInput = errors.New(
	"invalid recovery input",
)

type RecoveryRepository interface {
	Create(recovery *models.Recovery) (bool, error)
	Complete(recovery *models.Recovery) error
	GetByID(id string) (*models.Recovery, error)
	GetHistory() ([]*models.Recovery, error)
}

type RecoveryEventPublisher interface {
	PublishStarted(recovery *models.Recovery) error
	PublishCompleted(recovery *models.Recovery) error
}

type RecoveryService struct {
	repository RecoveryRepository
	publisher  RecoveryEventPublisher
	executor   RecoveryExecutor
}

type RecoveryPlan struct {
	WorkflowID    string
	IncidentID    string
	ServiceName   string
	TraceID       string
	CorrelationID string
	Action        string
	Target        string
}

func NewRecoveryService(
	repository RecoveryRepository,
	publisher RecoveryEventPublisher,
	executor RecoveryExecutor,
) *RecoveryService {

	return &RecoveryService{
		repository: repository,
		publisher:  publisher,
		executor:   executor,
	}
}

// HandleWorkflowStarted is the event-driven entry point.
func (s *RecoveryService) HandleWorkflowStarted(
	event sharedevents.Event,
) error {

	plan, err := s.GenerateRecoveryPlan(event)
	if err != nil {
		return err
	}

	recovery, created, err := s.startRecovery(plan)
	if err != nil {
		return err
	}

	// Duplicate workflow + incident.
	if !created {
		return nil
	}

	if err := s.ExecuteRecovery(plan); err != nil {

		recovery.Status = models.StatusFailed
		recovery.Error = err.Error()

		if completeErr := s.CompleteRecovery(
			recovery,
		); completeErr != nil {

			return fmt.Errorf(
				"recovery execution failed: %v; failed to record completion: %w",
				err,
				completeErr,
			)
		}

		return fmt.Errorf(
			"execute recovery: %w",
			err,
		)
	}

	recovery.Status = models.StatusCompleted
	recovery.Error = ""

	if err := s.CompleteRecovery(
		recovery,
	); err != nil {
		return err
	}

	return nil
}

// GenerateRecoveryPlan converts WorkflowStarted into
// a RecoveryPlan.
func (s *RecoveryService) GenerateRecoveryPlan(
	event sharedevents.Event,
) (RecoveryPlan, error) {

	payload, err := recoveryevents.DecodeWorkflowStarted(
		event,
	)

	if err != nil {
		return RecoveryPlan{}, err
	}

	return RecoveryPlan{
		WorkflowID:    payload.WorkflowID,
		IncidentID:    payload.IncidentID,
		TraceID:       event.TraceID,
		CorrelationID: event.CorrelationID,
		Action:        payload.Action,
		Target:        payload.Target,
	}, nil
}

// ExecuteRecovery executes a recovery plan.
func (s *RecoveryService) ExecuteRecovery(
	plan RecoveryPlan,
) error {

	if err := validateRequired(
		"workflow ID",
		plan.WorkflowID,
	); err != nil {
		return err
	}

	if err := validateRequired(
		"incident ID",
		plan.IncidentID,
	); err != nil {
		return err
	}

	if err := validateRequired(
		"action",
		plan.Action,
	); err != nil {
		return err
	}

	if err := validateRequired(
		"target",
		plan.Target,
	); err != nil {
		return err
	}

	if s == nil || s.executor == nil {
		return ErrRecoveryExecutorRequired
	}

	return s.executor.Execute(plan)
}

// StartRecovery is the HTTP/API entry point.
func (s *RecoveryService) StartRecovery(
	plan RecoveryPlan,
) (*models.Recovery, error) {

	recovery, created, err := s.startRecovery(plan)
	if err != nil {
		return nil, err
	}

	if !created {
		return nil, fmt.Errorf(
			"%w: a recovery already exists for workflow %q and incident %q",
			ErrInvalidInput,
			plan.WorkflowID,
			plan.IncidentID,
		)
	}

	// Execute immediately for manual/API recovery.
	if err := s.ExecuteRecovery(plan); err != nil {

		recovery.Status = models.StatusFailed
		recovery.Error = err.Error()

		if completeErr := s.CompleteRecovery(
			recovery,
		); completeErr != nil {

			return nil, fmt.Errorf(
				"recovery execution failed: %v; failed to record completion: %w",
				err,
				completeErr,
			)
		}

		return nil, fmt.Errorf(
			"execute recovery: %w",
			err,
		)
	}

	recovery.Status = models.StatusCompleted
	recovery.Error = ""

	if err := s.CompleteRecovery(
		recovery,
	); err != nil {
		return nil, err
	}

	return recovery, nil
}

func (s *RecoveryService) startRecovery(
	plan RecoveryPlan,
) (*models.Recovery, bool, error) {

	if err := validateRequired(
		"workflow ID",
		plan.WorkflowID,
	); err != nil {
		return nil, false, err
	}

	if err := validateRequired(
		"incident ID",
		plan.IncidentID,
	); err != nil {
		return nil, false, err
	}

	if err := validateRequired(
		"trace ID",
		plan.TraceID,
	); err != nil {
		return nil, false, err
	}

	if err := validateRequired(
		"action",
		plan.Action,
	); err != nil {
		return nil, false, err
	}

	if err := validateRequired(
		"target",
		plan.Target,
	); err != nil {
		return nil, false, err
	}

	if s == nil || s.repository == nil {
		return nil, false, errors.New(
			"recovery repository is required",
		)
	}

	recovery := &models.Recovery{
		RecoveryID:    generateRecoveryID(),
		WorkflowID:    plan.WorkflowID,
		IncidentID:    plan.IncidentID,
		TraceID:       plan.TraceID,
		CorrelationID: plan.CorrelationID,
		Action:        plan.Action,
		Target:        plan.Target,
		Status:        models.StatusRecovering,
		Attempt:       1,
		StartedAt:     time.Now().UTC(),
	}

	created, err := s.repository.Create(
		recovery,
	)

	if err != nil {
		return nil, false, fmt.Errorf(
			"create recovery: %w",
			err,
		)
	}

	if !created {
		return nil, false, nil
	}

	// Publish RecoveryStarted before executing the action.
	if s.publisher != nil {
		if err := s.publisher.PublishStarted(
			recovery,
		); err != nil {

			return nil, false, fmt.Errorf(
				"publish recovery started: %w",
				err,
			)
		}
	}

	return recovery, true, nil
}

// CompleteRecovery persists and publishes the final result.
func (s *RecoveryService) CompleteRecovery(
	recovery *models.Recovery,
) error {

	if recovery == nil {
		return errors.New(
			"recovery is required",
		)
	}

	if err := validateRequired(
		"recovery ID",
		recovery.RecoveryID,
	); err != nil {
		return err
	}

	if recovery.Status != models.StatusCompleted &&
		recovery.Status != models.StatusFailed {

		return fmt.Errorf(
			"%w: recovery status must be completed or failed",
			ErrInvalidInput,
		)
	}

	if recovery.CompletedAt == nil {
		completedAt := time.Now().UTC()
		recovery.CompletedAt = &completedAt
	}

	if s == nil || s.repository == nil {
		return errors.New(
			"recovery repository is required",
		)
	}

	if err := s.repository.Complete(
		recovery,
	); err != nil {

		return fmt.Errorf(
			"complete recovery %q: %w",
			recovery.RecoveryID,
			err,
		)
	}

	// Validation consumes RecoveryCompleted.
	if s.publisher != nil {
		if err := s.publisher.PublishCompleted(
			recovery,
		); err != nil {

			return fmt.Errorf(
				"publish recovery completed: %w",
				err,
			)
		}
	}

	return nil
}

func (s *RecoveryService) GetRecovery(
	id string,
) (*models.Recovery, error) {

	if err := validateRequired(
		"recovery ID",
		id,
	); err != nil {
		return nil, err
	}

	if s == nil || s.repository == nil {
		return nil, errors.New(
			"recovery repository is required",
		)
	}

	recovery, err := s.repository.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf(
			"get recovery %q: %w",
			id,
			err,
		)
	}

	return recovery, nil
}

func (s *RecoveryService) ListRecoveries() (
	[]*models.Recovery,
	error,
) {

	if s == nil || s.repository == nil {
		return nil, errors.New(
			"recovery repository is required",
		)
	}

	recoveries, err := s.repository.GetHistory()
	if err != nil {
		return nil, fmt.Errorf(
			"list recoveries: %w",
			err,
		)
	}

	return recoveries, nil
}

func validateRequired(
	name string,
	value string,
) error {

	if strings.TrimSpace(value) == "" {
		return fmt.Errorf(
			"%w: %s is required",
			ErrInvalidInput,
			name,
		)
	}

	return nil
}

func generateRecoveryID() string {
	return "rec-" + uuid.NewString()
}
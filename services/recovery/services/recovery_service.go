package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"

	recoveryevents "github.com/medapati-cloud/medapati-cloud/services/recovery/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/incident"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

var ErrInvalidInput = errors.New("invalid recovery input")

// defaultRecoverySteps is used when the workflow did not send its stored
// step order. Matches the frontend spec for GET /api/recovery/status.
var defaultRecoverySteps = []string{
	"Recovery completed",
	"Payment service recovered successfully",
	"Restart initiated",
}

type RecoveryRepository interface {
	Create(recovery *models.Recovery, steps []string) (bool, error)
	Complete(recovery *models.Recovery) error
	GetByID(id string) (*models.Recovery, error)
	GetHistory() ([]*models.Recovery, error)
	UpdateStep(recoveryID string, stepNumber int, status string, statement string) error
	GetSteps(recoveryID string) ([]*models.RecoveryStep, error)
	GetLatestRecoveryID() (string, error)
}

type RecoveryEventPublisher interface {
	PublishStarted(recovery *models.Recovery) error
	PublishCompleted(recovery *models.Recovery, steps []*models.RecoveryStep) error
}

type RecoveryService struct {
	repository    RecoveryRepository
	publisher     RecoveryEventPublisher
	executor      RecoveryExecutor
	incidentState IncidentStateUpdater
}

type IncidentStateUpdater interface {
	UpdateState(context.Context, string, string) error
}

type RecoveryPlan struct {
	WorkflowID    string
	IncidentID    string
	TraceID       string
	CorrelationID string
	Action        string
	Target        string

	// Steps is the ordered step list stored in the workflow database,
	// delivered inside the WorkflowStarted event. If empty, the default
	// recovery steps are used.
	Steps []string
}

func NewRecoveryService(
	repository RecoveryRepository,
	publisher RecoveryEventPublisher,
	executor RecoveryExecutor,
	incidentState IncidentStateUpdater,
) *RecoveryService {

	return &RecoveryService{
		repository:    repository,
		publisher:     publisher,
		executor:      executor,
		incidentState: incidentState,
	}
}

// HandleWorkflowStarted is the event-driven entry point (NATS).
func (s *RecoveryService) HandleWorkflowStarted(event sharedevents.Event) error {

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

	return s.runRecovery(recovery, plan)
}

// GenerateRecoveryPlan converts WorkflowStarted into a RecoveryPlan.
func (s *RecoveryService) GenerateRecoveryPlan(
	event sharedevents.Event,
) (RecoveryPlan, error) {

	payload, err := recoveryevents.DecodeWorkflowStarted(event)
	if err != nil {
		return RecoveryPlan{}, err
	}

	// The platform trace originates upstream and remains unchanged.
	traceID := strings.TrimSpace(event.TraceID)

	return RecoveryPlan{
		WorkflowID:    payload.WorkflowID,
		IncidentID:    payload.IncidentID,
		TraceID:       traceID,
		CorrelationID: event.CorrelationID,
		Action:        payload.Action,
		Target:        payload.Target,
		Steps:         payload.StepDescriptions(),
	}, nil
}
func (s *RecoveryService) StartRecovery(plan RecoveryPlan) (*models.Recovery, error) {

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

	if err := s.runRecovery(recovery, plan); err != nil {
		return nil, err
	}

	return recovery, nil
}

// runRecovery executes the steps, then persists and publishes the result.
func (s *RecoveryService) runRecovery(
	recovery *models.Recovery,
	plan RecoveryPlan,
) error {

	execErr := s.ExecuteRecovery(recovery.RecoveryID, plan)

	if execErr != nil {
		recovery.Status = models.StatusFailed
		recovery.Error = execErr.Error()
	} else {
		recovery.Status = models.StatusCompleted
		recovery.Error = ""
	}

	if err := s.CompleteRecovery(recovery); err != nil {
		if execErr != nil {
			return fmt.Errorf(
				"recovery execution failed: %v; failed to record completion: %w",
				execErr,
				err,
			)
		}
		return err
	}

	if execErr != nil {
		return fmt.Errorf("execute recovery: %w", execErr)
	}

	return nil
}

// ExecuteRecovery executes every step in order. Each step is marked
// in_progress, executed, then marked completed with a generated
// confirmation statement. It stops at the first failed step; the
// remaining steps stay pending.
func (s *RecoveryService) ExecuteRecovery(recoveryID string, plan RecoveryPlan) error {

	if err := validateRequired("workflow ID", plan.WorkflowID); err != nil {
		return err
	}

	if err := validateRequired("incident ID", plan.IncidentID); err != nil {
		return err
	}

	if err := validateRequired("action", plan.Action); err != nil {
		return err
	}

	if err := validateRequired("target", plan.Target); err != nil {
		return err
	}

	if s == nil || s.executor == nil {
		return ErrRecoveryExecutorRequired
	}

	if s.repository == nil {
		return errors.New("recovery repository is required")
	}

	steps := normalizeSteps(plan)
	total := len(steps)

	for i, description := range steps {
		stepNumber := i + 1

		if err := s.repository.UpdateStep(
			recoveryID, stepNumber, models.StepStatusInProgress, "",
		); err != nil {
			return fmt.Errorf("mark step %d in progress: %w", stepNumber, err)
		}

		if err := s.executor.ExecuteStep(plan, stepNumber, description); err != nil {

			if updateErr := s.repository.UpdateStep(
				recoveryID,
				stepNumber,
				models.StepStatusFailed,
				failureStatement(stepNumber, total, description, err),
			); updateErr != nil {
				slog.Error(
					"failed to record failed step",
					"recoveryId", recoveryID,
					"step", stepNumber,
					"error", updateErr,
				)
			}

			return fmt.Errorf("step %d: %w", stepNumber, err)
		}

		if err := s.repository.UpdateStep(
			recoveryID,
			stepNumber,
			models.StepStatusCompleted,
			successStatement(stepNumber, total, description),
		); err != nil {
			return fmt.Errorf("record step %d confirmation: %w", stepNumber, err)
		}
	}

	return nil
}

func (s *RecoveryService) startRecovery(
	plan RecoveryPlan,
) (*models.Recovery, bool, error) {

	if err := validateRequired("workflow ID", plan.WorkflowID); err != nil {
		return nil, false, err
	}

	if err := validateRequired("incident ID", plan.IncidentID); err != nil {
		return nil, false, err
	}

	if err := validateRequired("trace ID", plan.TraceID); err != nil {
		return nil, false, err
	}

	if err := validateRequired("action", plan.Action); err != nil {
		return nil, false, err
	}

	if err := validateRequired("target", plan.Target); err != nil {
		return nil, false, err
	}

	if s == nil || s.repository == nil {
		return nil, false, errors.New("recovery repository is required")
	}

	recovery := &models.Recovery{
		RecoveryID:    generateRecoveryID(),
		WorkflowID:    plan.WorkflowID,
		IncidentID:    plan.IncidentID,
		ServiceName:   "recovery-service",
		TraceID:       plan.TraceID,
		CorrelationID: plan.CorrelationID,
		Action:        plan.Action,
		Target:        plan.Target,
		Status:        models.StatusRecovering,
		Attempt:       1,
		StartedAt:     time.Now().UTC(),
	}

	// Recovery row + pending step rows are saved in one transaction.
	created, err := s.repository.Create(recovery, normalizeSteps(plan))
	if err != nil {
		return nil, false, fmt.Errorf("create recovery: %w", err)
	}

	if !created {
		return nil, false, nil
	}

	// Publish RecoveryStarted before executing.
	if s.publisher != nil {
		if err := s.publisher.PublishStarted(recovery); err != nil {
			return nil, false, fmt.Errorf("publish recovery started: %w", err)
		}
	}

	return recovery, true, nil
}

// CompleteRecovery persists the final result and publishes
// RecoveryCompleted (with the step statements) for Validation.
func (s *RecoveryService) CompleteRecovery(recovery *models.Recovery) error {

	if recovery == nil {
		return errors.New("recovery is required")
	}

	if err := validateRequired("recovery ID", recovery.RecoveryID); err != nil {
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
		return errors.New("recovery repository is required")
	}

	if err := s.repository.Complete(recovery); err != nil {
		return fmt.Errorf("complete recovery %q: %w", recovery.RecoveryID, err)
	}

	// Charlie team's contract requires RECOVERING before publishing a
	// successful completion. A failed execution still reports its failure
	// downstream without claiming that Incident entered RECOVERING.
	if recovery.Status == models.StatusCompleted {
		if s.incidentState == nil {
			return fmt.Errorf("Incident Service state updater is not configured")
		}
		if err := s.incidentState.UpdateState(context.Background(), recovery.IncidentID, incident.StateRecovering); err != nil {
			return fmt.Errorf("set incident %s to RECOVERING: %w", recovery.IncidentID, err)
		}
	}

	if s.publisher != nil {
		steps, err := s.repository.GetSteps(recovery.RecoveryID)
		if err != nil {
			return fmt.Errorf("load recovery steps: %w", err)
		}

		if err := s.publisher.PublishCompleted(recovery, steps); err != nil {
			return fmt.Errorf("publish recovery completed: %w", err)
		}
	}

	return nil
}

func (s *RecoveryService) GetRecovery(id string) (*models.Recovery, error) {

	if err := validateRequired("recovery ID", id); err != nil {
		return nil, err
	}

	if s == nil || s.repository == nil {
		return nil, errors.New("recovery repository is required")
	}

	recovery, err := s.repository.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("get recovery %q: %w", id, err)
	}

	return recovery, nil
}

func (s *RecoveryService) ListRecoveries() ([]*models.Recovery, error) {

	if s == nil || s.repository == nil {
		return nil, errors.New("recovery repository is required")
	}

	recoveries, err := s.repository.GetHistory()
	if err != nil {
		return nil, fmt.Errorf("list recoveries: %w", err)
	}

	return recoveries, nil
}

// GetSteps returns the recorded steps for a recovery.
func (s *RecoveryService) GetSteps(recoveryID string) ([]*models.RecoveryStep, error) {

	if err := validateRequired("recovery ID", recoveryID); err != nil {
		return nil, err
	}

	if s == nil || s.repository == nil {
		return nil, errors.New("recovery repository is required")
	}

	steps, err := s.repository.GetSteps(recoveryID)
	if err != nil {
		return nil, fmt.Errorf("get recovery steps %q: %w", recoveryID, err)
	}

	return steps, nil
}

// GetStatements builds the JSON statements document for a recovery.
func (s *RecoveryService) GetStatements(recoveryID string) (*models.RecoveryStatements, error) {

	recovery, err := s.GetRecovery(recoveryID)
	if err != nil {
		return nil, err
	}

	steps, err := s.GetSteps(recoveryID)
	if err != nil {
		return nil, err
	}

	return &models.RecoveryStatements{
		RecoveryID:  recovery.RecoveryID,
		WorkflowID:  recovery.WorkflowID,
		IncidentID:  recovery.IncidentID,
		Status:      recovery.Status,
		GeneratedAt: time.Now().UTC(),
		Statements:  steps,
	}, nil
}

// LatestRecoveryID returns the most recently started recovery's ID.
func (s *RecoveryService) LatestRecoveryID() (string, error) {

	if s == nil || s.repository == nil {
		return "", errors.New("recovery repository is required")
	}

	recoveryID, err := s.repository.GetLatestRecoveryID()
	if err != nil {
		return "", fmt.Errorf("get latest recovery: %w", err)
	}

	return recoveryID, nil
}

func successStatement(step, total int, description string) string {
	return fmt.Sprintf(
		"Step %d of %d executed successfully: %s",
		step, total, description,
	)
}

func failureStatement(step, total int, description string, err error) string {
	return fmt.Sprintf(
		"Step %d of %d failed: %s (%v)",
		step, total, description, err,
	)
}

// normalizeSteps returns the step descriptions from the workflow, or the
// default recovery steps when the workflow did not supply any.
func normalizeSteps(plan RecoveryPlan) []string {

	steps := make([]string, 0, len(plan.Steps))

	for _, step := range plan.Steps {
		if trimmed := strings.TrimSpace(step); trimmed != "" {
			steps = append(steps, trimmed)
		}
	}

	if len(steps) == 0 {
		return append([]string(nil), defaultRecoverySteps...)
	}

	return steps
}

func validateRequired(name string, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s is required", ErrInvalidInput, name)
	}
	return nil
}

func generateRecoveryID() string {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("rec-%d", time.Now().UnixNano())
	}

	return "rec-" + hex.EncodeToString(b)
}

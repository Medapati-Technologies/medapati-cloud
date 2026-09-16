package services

import (
	"errors"
	"fmt"
	"log"
	"strings"
)

var ErrRecoveryCommandPublisherRequired = errors.New("recovery command publisher is required")

// RecoveryCommandPublisher sends the recovery operation to the service that owns the workflow.
type RecoveryCommandPublisher interface {
	PublishRecoveryCommand(workflowID, incidentID, correlationID string) error
}

type recoveryExecutor struct {
	publisher RecoveryCommandPublisher
	logger    *log.Logger
}

func NewRecoveryExecutor(publisher RecoveryCommandPublisher, logger *log.Logger) RecoveryExecutor {
	if logger == nil {
		logger = log.Default()
	}
	return &recoveryExecutor{publisher: publisher, logger: logger}
}

func (e *recoveryExecutor) Execute(plan RecoveryPlan) error {
	if err := validateRecoveryPlan(plan); err != nil {
		e.logger.Printf("recovery execution rejected: %v", err)
		return err
	}
	if e.publisher == nil {
		e.logger.Printf("recovery execution unavailable for workflow %q: %v", plan.WorkflowID, ErrRecoveryCommandPublisherRequired)
		return ErrRecoveryCommandPublisherRequired
	}

	if err := e.publisher.PublishRecoveryCommand(plan.WorkflowID, plan.IncidentID, plan.CorrelationID); err != nil {
		e.logger.Printf("recovery command publish failed for workflow %q and incident %q: %v", plan.WorkflowID, plan.IncidentID, err)
		return fmt.Errorf("publish recovery command: %w", err)
	}

	e.logger.Printf("recovery command published for workflow %q and incident %q", plan.WorkflowID, plan.IncidentID)
	return nil
}

func validateRecoveryPlan(plan RecoveryPlan) error {
	if strings.TrimSpace(plan.WorkflowID) == "" {
		return fmt.Errorf("%w: workflow ID is required", ErrInvalidInput)
	}
	if strings.TrimSpace(plan.IncidentID) == "" {
		return fmt.Errorf("%w: incident ID is required", ErrInvalidInput)
	}
	return nil
}

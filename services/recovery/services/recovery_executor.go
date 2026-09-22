package services

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

var ErrRecoveryExecutorRequired = errors.New("recovery executor is required")

var ErrUnsupportedRecoveryAction = errors.New("unsupported recovery action")

// RecoveryExecutor executes one step of a recovery plan.
type RecoveryExecutor interface {
	ExecuteStep(plan RecoveryPlan, stepNumber int, description string) error
}

type recoveryExecutor struct {
	// stepDelay simulates the time a real step takes, so the frontend
	// polling GET /api/recovery/status can see each step progress.
	stepDelay time.Duration
}

func NewRecoveryExecutor() RecoveryExecutor {
	return &recoveryExecutor{}
}

// NewRecoveryExecutorWithDelay returns an executor that waits stepDelay
// while executing each step.
func NewRecoveryExecutorWithDelay(stepDelay time.Duration) RecoveryExecutor {
	return &recoveryExecutor{stepDelay: stepDelay}
}

// ExecuteStep validates the plan and executes one step.
//
// The real remediation mechanism (Docker / Kubernetes / SSH / HTTP) is
// not defined by the platform docs, so this stays the execution
// boundary: it logs the step and reports success.
func (e *recoveryExecutor) ExecuteStep(
	plan RecoveryPlan,
	stepNumber int,
	description string,
) error {

	if e == nil {
		return ErrRecoveryExecutorRequired
	}

	if err := validateRecoveryPlan(plan); err != nil {
		return err
	}

	action := strings.ToLower(strings.TrimSpace(plan.Action))

	switch action {
	case "restart_service", "reset_state", "restore_dependency":

		if e.stepDelay > 0 {
			time.Sleep(e.stepDelay)
		}

		slog.Info(
			"recovery step executed",
			"action", action,
			"target", plan.Target,
			"step", stepNumber,
			"description", description,
			"workflowId", plan.WorkflowID,
			"incidentId", plan.IncidentID,
		)

		return nil

	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedRecoveryAction, plan.Action)
	}
}

func validateRecoveryPlan(plan RecoveryPlan) error {
	if strings.TrimSpace(plan.WorkflowID) == "" {
		return fmt.Errorf("%w: workflow ID is required", ErrInvalidInput)
	}

	if strings.TrimSpace(plan.IncidentID) == "" {
		return fmt.Errorf("%w: incident ID is required", ErrInvalidInput)
	}

	if strings.TrimSpace(plan.Action) == "" {
		return fmt.Errorf("%w: recovery action is required", ErrInvalidInput)
	}

	if strings.TrimSpace(plan.Target) == "" {
		return fmt.Errorf("%w: recovery target is required", ErrInvalidInput)
	}

	return nil
}
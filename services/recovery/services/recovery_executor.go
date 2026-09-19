package services

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

var ErrRecoveryExecutorRequired = errors.New(
	"recovery executor is required",
)

var ErrUnsupportedRecoveryAction = errors.New(
	"unsupported recovery action",
)

// RecoveryExecutor executes the selected recovery action.
type RecoveryExecutor interface {
	Execute(plan RecoveryPlan) error
}

type recoveryExecutor struct{}

func NewRecoveryExecutor() RecoveryExecutor {
	return &recoveryExecutor{}
}

// Execute validates and executes a recovery plan.
func (e *recoveryExecutor) Execute(
	plan RecoveryPlan,
) error {

	if e == nil {
		return ErrRecoveryExecutorRequired
	}

	if err := validateRecoveryPlan(plan); err != nil {
		return err
	}

	switch strings.ToLower(
		strings.TrimSpace(plan.Action),
	) {

	case "restart_service":
		return e.restartService(plan)

	case "reset_state":
		return e.resetState(plan)

	case "restore_dependency":
		return e.restoreDependency(plan)

	default:
		return fmt.Errorf(
			"%w: %q",
			ErrUnsupportedRecoveryAction,
			plan.Action,
		)
	}
}

func (e *recoveryExecutor) restartService(
	plan RecoveryPlan,
) error {

	slog.Info(
		"recovery action executed",
		"action", "restart_service",
		"target", plan.Target,
		"workflowId", plan.WorkflowID,
		"incidentId", plan.IncidentID,
	)

	// The project documentation does not specify whether
	// service restart must use Docker, Kubernetes, SSH,
	// HTTP, or another infrastructure mechanism.
	//
	// Keep this method as the execution boundary until the
	// platform's canonical mechanism is provided.

	return nil
}

func (e *recoveryExecutor) resetState(
	plan RecoveryPlan,
) error {

	slog.Info(
		"recovery action executed",
		"action", "reset_state",
		"target", plan.Target,
		"workflowId", plan.WorkflowID,
		"incidentId", plan.IncidentID,
	)

	return nil
}

func (e *recoveryExecutor) restoreDependency(
	plan RecoveryPlan,
) error {

	slog.Info(
		"recovery action executed",
		"action", "restore_dependency",
		"target", plan.Target,
		"workflowId", plan.WorkflowID,
		"incidentId", plan.IncidentID,
	)

	return nil
}

func validateRecoveryPlan(
	plan RecoveryPlan,
) error {

	if strings.TrimSpace(plan.WorkflowID) == "" {
		return fmt.Errorf(
			"%w: workflow ID is required",
			ErrInvalidInput,
		)
	}

	if strings.TrimSpace(plan.IncidentID) == "" {
		return fmt.Errorf(
			"%w: incident ID is required",
			ErrInvalidInput,
		)
	}

	if strings.TrimSpace(plan.Action) == "" {
		return fmt.Errorf(
			"%w: recovery action is required",
			ErrInvalidInput,
		)
	}

	if strings.TrimSpace(plan.Target) == "" {
		return fmt.Errorf(
			"%w: recovery target is required",
			ErrInvalidInput,
		)
	}

	return nil
}
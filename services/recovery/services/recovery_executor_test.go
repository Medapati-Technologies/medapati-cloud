package services

import (
	"errors"
	"testing"
)

func TestExecutor_RestartService(t *testing.T) {

	executor := NewRecoveryExecutor()

	err := executor.Execute(
		RecoveryPlan{
			WorkflowID: "wf-1",
			IncidentID: "inc-1",
			TraceID:    "trace-1",
			Action:     "restart_service",
			Target:     "payments",
		},
	)

	if err != nil {
		t.Fatalf(
			"restart_service failed: %v",
			err,
		)
	}
}

func TestExecutor_ResetState(t *testing.T) {

	executor := NewRecoveryExecutor()

	err := executor.Execute(
		RecoveryPlan{
			WorkflowID: "wf-1",
			IncidentID: "inc-1",
			TraceID:    "trace-1",
			Action:     "reset_state",
			Target:     "payments",
		},
	)

	if err != nil {
		t.Fatalf(
			"reset_state failed: %v",
			err,
		)
	}
}

func TestExecutor_RestoreDependency(t *testing.T) {

	executor := NewRecoveryExecutor()

	err := executor.Execute(
		RecoveryPlan{
			WorkflowID: "wf-1",
			IncidentID: "inc-1",
			TraceID:    "trace-1",
			Action:     "restore_dependency",
			Target:     "database",
		},
	)

	if err != nil {
		t.Fatalf(
			"restore_dependency failed: %v",
			err,
		)
	}
}

func TestExecutor_RejectsIncompletePlan(t *testing.T) {

	executor := NewRecoveryExecutor()

	err := executor.Execute(
		RecoveryPlan{
			IncidentID: "inc-1",
			Action:     "restart_service",
			Target:     "payments",
		},
	)

	if !errors.Is(
		err,
		ErrInvalidInput,
	) {
		t.Errorf(
			"expected ErrInvalidInput, got %v",
			err,
		)
	}
}

func TestExecutor_RejectsMissingAction(t *testing.T) {

	executor := NewRecoveryExecutor()

	err := executor.Execute(
		RecoveryPlan{
			WorkflowID: "wf-1",
			IncidentID: "inc-1",
			Target:     "payments",
		},
	)

	if !errors.Is(
		err,
		ErrInvalidInput,
	) {
		t.Errorf(
			"expected ErrInvalidInput, got %v",
			err,
		)
	}
}

func TestExecutor_RejectsMissingTarget(t *testing.T) {

	executor := NewRecoveryExecutor()

	err := executor.Execute(
		RecoveryPlan{
			WorkflowID: "wf-1",
			IncidentID: "inc-1",
			Action:     "restart_service",
		},
	)

	if !errors.Is(
		err,
		ErrInvalidInput,
	) {
		t.Errorf(
			"expected ErrInvalidInput, got %v",
			err,
		)
	}
}

func TestExecutor_RejectsUnsupportedAction(t *testing.T) {

	executor := NewRecoveryExecutor()

	err := executor.Execute(
		RecoveryPlan{
			WorkflowID: "wf-1",
			IncidentID: "inc-1",
			Action:     "delete_everything",
			Target:     "payments",
		},
	)

	if !errors.Is(
		err,
		ErrUnsupportedRecoveryAction,
	) {
		t.Errorf(
			"expected ErrUnsupportedRecoveryAction, got %v",
			err,
		)
	}
}
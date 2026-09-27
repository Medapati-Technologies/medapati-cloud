package services

import (
	"errors"
	"testing"
)

func TestExecutor_ExecutesSupportedActions(t *testing.T) {
	for _, action := range []string{"restart_service", "reset_state", "restore_dependency"} {
		err := NewRecoveryExecutor().ExecuteStep(
			RecoveryPlan{WorkflowID: "wf-1", IncidentID: "inc-1", Action: action, Target: "payments"},
			1,
			"step",
		)
		if err != nil {
			t.Errorf("%s failed: %v", action, err)
		}
	}
}

func TestExecutor_RejectsIncompletePlan(t *testing.T) {
	plans := []RecoveryPlan{
		{IncidentID: "inc-1", Action: "restart_service", Target: "payments"},
		{WorkflowID: "wf-1", IncidentID: "inc-1", Target: "payments"},
		{WorkflowID: "wf-1", IncidentID: "inc-1", Action: "restart_service"},
	}

	for _, plan := range plans {
		if err := NewRecoveryExecutor().ExecuteStep(plan, 1, "step"); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for %+v, got %v", plan, err)
		}
	}
}

func TestExecutor_RejectsUnsupportedAction(t *testing.T) {
	err := NewRecoveryExecutor().ExecuteStep(
		RecoveryPlan{WorkflowID: "wf-1", IncidentID: "inc-1", Action: "delete_everything", Target: "payments"},
		1,
		"step",
	)

	if !errors.Is(err, ErrUnsupportedRecoveryAction) {
		t.Errorf("expected ErrUnsupportedRecoveryAction, got %v", err)
	}
}
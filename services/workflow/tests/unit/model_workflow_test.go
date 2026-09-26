package unit_test

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
)

func TestWorkflow_CanTransitionTo(t *testing.T) {
	cases := []struct {
		name string
		from model.WorkflowStatus
		to   model.WorkflowStatus
		want bool
	}{
		{"pending to running is allowed", model.WorkflowStatusPending, model.WorkflowStatusRunning, true},
		{"pending to cancelled is allowed", model.WorkflowStatusPending, model.WorkflowStatusCancelled, true},
		{"pending to completed is not allowed", model.WorkflowStatusPending, model.WorkflowStatusCompleted, false},
		{"running to paused is allowed", model.WorkflowStatusRunning, model.WorkflowStatusPaused, true},
		{"running to completed is allowed", model.WorkflowStatusRunning, model.WorkflowStatusCompleted, true},
		{"running to failed is allowed", model.WorkflowStatusRunning, model.WorkflowStatusFailed, true},
		{"running to cancelled is allowed", model.WorkflowStatusRunning, model.WorkflowStatusCancelled, true},
		{"paused to running is allowed", model.WorkflowStatusPaused, model.WorkflowStatusRunning, true},
		{"paused to completed is not allowed", model.WorkflowStatusPaused, model.WorkflowStatusCompleted, false},
		{"completed is terminal", model.WorkflowStatusCompleted, model.WorkflowStatusRunning, false},
		{"cancelled is terminal", model.WorkflowStatusCancelled, model.WorkflowStatusRunning, false},
		{"failed is terminal", model.WorkflowStatusFailed, model.WorkflowStatusRunning, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &model.Workflow{Status: tc.from}
			if got := w.CanTransitionTo(tc.to); got != tc.want {
				t.Errorf("CanTransitionTo(%s -> %s) = %v, want %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}

func TestWorkflow_TransitionTo(t *testing.T) {
	w := &model.Workflow{Status: model.WorkflowStatusPending}

	if err := w.TransitionTo(model.WorkflowStatusRunning); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w.Status != model.WorkflowStatusRunning {
		t.Errorf("status = %s, want running", w.Status)
	}

	// An illegal transition must both return an error and leave the
	// workflow's status untouched -- a caller that ignores the error
	// must not silently end up with corrupted state.
	if err := w.TransitionTo(model.WorkflowStatusPending); err == nil {
		t.Fatal("expected error transitioning running -> pending, got nil")
	}
	if w.Status != model.WorkflowStatusRunning {
		t.Errorf("status should remain unchanged after a failed transition, got %s", w.Status)
	}
}

func TestWorkflow_IsTerminal(t *testing.T) {
	terminal := []model.WorkflowStatus{
		model.WorkflowStatusCompleted, model.WorkflowStatusCancelled, model.WorkflowStatusFailed,
	}
	for _, s := range terminal {
		if w := (&model.Workflow{Status: s}); !w.IsTerminal() {
			t.Errorf("%s should be terminal", s)
		}
	}

	nonTerminal := []model.WorkflowStatus{
		model.WorkflowStatusPending, model.WorkflowStatusRunning, model.WorkflowStatusPaused,
	}
	for _, s := range nonTerminal {
		if w := (&model.Workflow{Status: s}); w.IsTerminal() {
			t.Errorf("%s should not be terminal", s)
		}
	}
}

func TestWorkflow_IsEditable(t *testing.T) {
	if w := (&model.Workflow{Status: model.WorkflowStatusPending}); !w.IsEditable() {
		t.Error("pending workflow should be editable")
	}
	if w := (&model.Workflow{Status: model.WorkflowStatusRunning}); w.IsEditable() {
		t.Error("running workflow should not be editable")
	}
}

func TestWorkflow_IsDeletable(t *testing.T) {
	deletable := []model.WorkflowStatus{
		model.WorkflowStatusPending, model.WorkflowStatusCompleted,
		model.WorkflowStatusCancelled, model.WorkflowStatusFailed,
	}
	for _, s := range deletable {
		if w := (&model.Workflow{Status: s}); !w.IsDeletable() {
			t.Errorf("%s workflow should be deletable", s)
		}
	}

	notDeletable := []model.WorkflowStatus{model.WorkflowStatusRunning, model.WorkflowStatusPaused}
	for _, s := range notDeletable {
		if w := (&model.Workflow{Status: s}); w.IsDeletable() {
			t.Errorf("%s workflow should not be deletable", s)
		}
	}
}

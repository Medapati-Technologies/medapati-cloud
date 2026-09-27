// Package model defines the Workflow Service's domain types and the
// workflow state machine. These are the platform's internal
// representation of a workflow -- distinct from the DTOs that cross
// the HTTP boundary (see internal/dto) so the database shape and the
// public API contract can evolve independently.
package model

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// WorkflowStatus is the lifecycle state of a workflow.
type WorkflowStatus string

const (
	WorkflowStatusPending   WorkflowStatus = "pending"
	WorkflowStatusRunning   WorkflowStatus = "running"
	WorkflowStatusPaused    WorkflowStatus = "paused"
	WorkflowStatusCompleted WorkflowStatus = "completed"
	WorkflowStatusCancelled WorkflowStatus = "cancelled"
	WorkflowStatusFailed    WorkflowStatus = "failed"
)

// StepStatus is the lifecycle state of an individual workflow step.
type StepStatus string

const (
	StepStatusPending   StepStatus = "pending"
	StepStatusRunning   StepStatus = "running"
	StepStatusCompleted StepStatus = "completed"
	StepStatusFailed    StepStatus = "failed"
	StepStatusSkipped   StepStatus = "skipped"
)

// allowedTransitions encodes the workflow state machine: for each
// state, the set of states it may legally move to.
var allowedTransitions = map[WorkflowStatus]map[WorkflowStatus]bool{
	WorkflowStatusPending: {
		WorkflowStatusRunning:   true,
		WorkflowStatusCancelled: true,
	},
	WorkflowStatusRunning: {
		WorkflowStatusPaused:    true,
		WorkflowStatusCompleted: true,
		WorkflowStatusFailed:    true,
		WorkflowStatusCancelled: true,
	},
	WorkflowStatusPaused: {
		WorkflowStatusRunning:   true,
		WorkflowStatusCancelled: true,
	},
}

// WorkflowIDPrefix, CorrelationIDPrefix are the shared Medapati Cloud
// ID prefixes.
const (
	WorkflowIDPrefix    = "wf-"
	CorrelationIDPrefix = "corr-"
)

// NewWorkflowID generates a new workflow ID in the shared "wf-" format.
func NewWorkflowID() string {
	return WorkflowIDPrefix + uuid.New().String()
}

// NewCorrelationID generates a new correlation ID in the shared
// "corr-" format.
func NewCorrelationID() string {
	return CorrelationIDPrefix + uuid.New().String()
}

// Workflow is the aggregate root: one response run tied to a single
// incident/correlation chain, with an ordered set of steps.
type Workflow struct {
	ID             string
	EventID        string
	EventType      string
	IncidentID     string
	CorrelationID  string
	TraceID        string
	Name           string
	Status         WorkflowStatus
	TriggerSource  string
	ImpactSnapshot json.RawMessage
	Steps          []WorkflowStep
	CreatedAt      time.Time
	StartedAt      *time.Time
	CompletedAt    *time.Time
	UpdatedAt      time.Time
}

// WorkflowStep is one action within a workflow's plan.
type WorkflowStep struct {
	ID             uuid.UUID
	WorkflowID     string
	StepOrder      int
	ActionType     string
	Description    string
	Target         json.RawMessage
	Reason         string
	ExpectedResult string
	Status         StepStatus
	Input          json.RawMessage
	Output         json.RawMessage
	StartedAt      *time.Time
	CompletedAt    *time.Time
}

// WorkflowEvent is an audit record for a workflow state transition.
type WorkflowEvent struct {
	ID         uuid.UUID
	WorkflowID string
	EventType  string
	Payload    json.RawMessage
	OccurredAt time.Time
}

// CanTransitionTo reports whether moving from the workflow's current
// status to target is a legal state transition.
func (w *Workflow) CanTransitionTo(target WorkflowStatus) bool {
	next, ok := allowedTransitions[w.Status]
	if !ok {
		return false
	}
	return next[target]
}

// IsTerminal reports whether the workflow is in a state that will
// never transition again.
func (w *Workflow) IsTerminal() bool {
	return w.Status == WorkflowStatusCompleted ||
		w.Status == WorkflowStatusCancelled ||
		w.Status == WorkflowStatusFailed
}

// TransitionTo moves the workflow to target if the transition is legal.
func (w *Workflow) TransitionTo(target WorkflowStatus) error {
	if !w.CanTransitionTo(target) {
		return fmt.Errorf(
			"invalid state transition: cannot move from %q to %q",
			w.Status,
			target,
		)
	}
	w.Status = target
	return nil
}

// IsEditable reports whether the workflow's definition may still be changed.
func (w *Workflow) IsEditable() bool {
	return w.Status == WorkflowStatusPending
}

// IsDeletable reports whether the workflow may be removed.
func (w *Workflow) IsDeletable() bool {
	return w.Status == WorkflowStatusPending || w.IsTerminal()
}

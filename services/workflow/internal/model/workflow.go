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
// state, the set of states it may legally move to. This lives on the
// Model layer (not Service) so the transition rule is testable in
// isolation and cannot be bypassed by a new caller reimplementing its
// own check.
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
	// Completed, Cancelled, and Failed are terminal: no outgoing
	// transitions. Deliberately absent from the map (nil lookup
	// yields "not allowed"), rather than listed with an empty set,
	// to make terminality obvious at a glance.
}

// WorkflowIDPrefix, CorrelationIDPrefix are the shared Medapati Cloud
// ID prefixes from the Shared Keywords, Variables & Contracts
// Reference (section 9, "ID Formats"). Replay Service depends on
// these exact prefixes to link events across services -- never
// change them.
const (
	WorkflowIDPrefix    = "wf-"
	CorrelationIDPrefix = "corr-"
)

// NewWorkflowID generates a new workflow ID in the shared "wf-"
// format.
func NewWorkflowID() string {
	return WorkflowIDPrefix + uuid.New().String()
}

// NewCorrelationID generates a new correlation ID in the shared
// "corr-" format. Only used when a workflow is created manually, with
// no prior event chain to inherit a correlationId from.
func NewCorrelationID() string {
	return CorrelationIDPrefix + uuid.New().String()
}

// Workflow is the aggregate root: one response run tied to a single
// incident/correlation chain, with an ordered set of steps.
//
// ID, IncidentID, and CorrelationID are plain strings, not uuid.UUID,
// because the shared contract defines them as prefixed strings
// ("wf-...", "inc-...", "corr-..."), not bare UUIDs. IncidentID in
// particular is always assigned by incident-service and must be
// stored and forwarded exactly as received -- it is never parsed or
// re-validated as a UUID here.
type Workflow struct {
	ID             string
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
	ID          uuid.UUID
	WorkflowID  string
	StepOrder   int
	ActionType  string
	Status      StepStatus
	Input       json.RawMessage
	Output      json.RawMessage
	StartedAt   *time.Time
	CompletedAt *time.Time
}

// WorkflowEvent is an append-only audit record of a state transition
// or other notable occurrence on a workflow. This is what Replay
// Service ultimately draws on to reconstruct a readable timeline.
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
		// Current status is terminal or unrecognized -- no
		// transitions are possible.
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

// TransitionTo moves the workflow to target if the transition is
// legal, returning a descriptive error otherwise. Callers (Service
// layer) should always go through this method rather than assigning
// w.Status directly, so the rule cannot be silently skipped.
func (w *Workflow) TransitionTo(target WorkflowStatus) error {
	if !w.CanTransitionTo(target) {
		return fmt.Errorf("invalid state transition: cannot move from %q to %q", w.Status, target)
	}
	w.Status = target
	return nil
}

// IsEditable reports whether the workflow's definition (name, steps)
// may still be changed. Only true before execution has begun.
func (w *Workflow) IsEditable() bool {
	return w.Status == WorkflowStatusPending
}

// IsDeletable reports whether the workflow may be removed. A
// workflow that is actively running should be cancelled first, not
// deleted out from under itself.
func (w *Workflow) IsDeletable() bool {
	return w.Status == WorkflowStatusPending || w.IsTerminal()
}

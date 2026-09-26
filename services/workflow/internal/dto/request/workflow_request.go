// Package request defines the shapes of data the Workflow Service
// accepts over HTTP. Kept separate from internal/model so the public
// API contract can stay stable even as the database schema evolves.
package request

import (
	"encoding/json"
	"fmt"
)

// StepRequest describes one action within a workflow's plan, as
// supplied by a client on create/update.
type StepRequest struct {
	StepOrder      int             `json:"stepOrder"`
	ActionType     string          `json:"actionType"`
	Description    string          `json:"description"`
	Target         json.RawMessage `json:"target,omitempty"`
	Reason         string          `json:"reason"`
	ExpectedResult string          `json:"expectedResult"`
	Input          json.RawMessage `json:"input,omitempty"`
}

// CreateWorkflowRequest is the body of POST /api/v1/workflows.
//
// CorrelationID is optional: when a workflow is created manually
// (triggerSource == "manual"), there may be no prior event chain to
// inherit from, so the service generates a new one. When triggered by
// the ImpactCalculated consumer, the correlationId always comes from
// the event envelope, never from this DTO.
type CreateWorkflowRequest struct {
	IncidentID     string          `json:"incidentId"`
	CorrelationID  string          `json:"correlationId,omitempty"`
	Name           string          `json:"name"`
	TriggerSource  string          `json:"triggerSource,omitempty"`
	ImpactSnapshot json.RawMessage `json:"impactSnapshot,omitempty"`
	Steps          []StepRequest   `json:"steps,omitempty"`
}

// Validate applies the field-level rules from the Workflow Service API
// design. It returns a single descriptive error naming the first
// problem found -- good enough for a 400 response; it does not try to
// accumulate every violation at once.
func (r *CreateWorkflowRequest) Validate() error {
	if r.IncidentID == "" {
		return fmt.Errorf("incidentId is required")
	}
	if r.Name == "" {
		return fmt.Errorf("name is required")
	}
	seen := make(map[int]bool, len(r.Steps))
	for _, step := range r.Steps {
		if step.ActionType == "" {
			return fmt.Errorf("steps[].actionType is required")
		}
		if seen[step.StepOrder] {
			return fmt.Errorf("duplicate stepOrder %d in steps", step.StepOrder)
		}
		seen[step.StepOrder] = true
	}
	return nil
}

// UpdateWorkflowRequest is the body of PUT /api/v1/workflows/{id}.
// Only permitted while the workflow is still in the "pending" state --
// enforced by model.Workflow.IsEditable(), not here.
type UpdateWorkflowRequest struct {
	Name  string        `json:"name"`
	Steps []StepRequest `json:"steps,omitempty"`
}

func (r *UpdateWorkflowRequest) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("name is required")
	}
	seen := make(map[int]bool, len(r.Steps))
	for _, step := range r.Steps {
		if step.ActionType == "" {
			return fmt.Errorf("steps[].actionType is required")
		}
		if seen[step.StepOrder] {
			return fmt.Errorf("duplicate stepOrder %d in steps", step.StepOrder)
		}
		seen[step.StepOrder] = true
	}
	return nil
}

// CancelWorkflowRequest is the optional body of
// POST /api/v1/workflows/{id}/cancel.
type CancelWorkflowRequest struct {
	Reason string `json:"reason,omitempty"`
}

// ListWorkflowsQuery captures the accepted query parameters of
// GET /api/v1/workflows. Parsed by the controller from the raw query
// string; kept as its own type so the Service layer never touches
// net/url directly.
type ListWorkflowsQuery struct {
	Status     string
	IncidentID string
	Page       int
	PageSize   int
}

// Validate checks the parsed query for obviously invalid values.
// Valid status values are re-checked here even though the Model layer
// also defines them, because this failure must map to a 400 at the
// API boundary -- before anything touches the database.
func (q *ListWorkflowsQuery) Validate() error {
	validStatuses := map[string]bool{
		"": true, "pending": true, "running": true, "paused": true,
		"completed": true, "cancelled": true, "failed": true,
	}
	if !validStatuses[q.Status] {
		return fmt.Errorf("status must be one of pending, running, paused, completed, cancelled, failed")
	}
	if q.Page < 1 {
		return fmt.Errorf("page must be >= 1")
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		return fmt.Errorf("pageSize must be between 1 and 100")
	}
	return nil
}

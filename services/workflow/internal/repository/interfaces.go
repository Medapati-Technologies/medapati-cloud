package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
)

// ListFilter narrows the result set of List. Zero values mean "no
// filter" for that field.
type ListFilter struct {
	Status     string
	IncidentID *string
	Page       int
	PageSize   int
}

// WorkflowRepository is pure data access for workflows, their steps,
// and their audit events. It knows nothing about HTTP, events, or
// business rules -- that all lives in the Service layer, which
// depends on this interface rather than a concrete Postgres type so
// it can be tested against a mock.
type WorkflowRepository interface {
	// Create persists a new workflow and its steps in a single
	// transaction. On success, w.CreatedAt/UpdatedAt and each
	// step's ID are populated from the database defaults.
	Create(ctx context.Context, w *model.Workflow) error

	// GetByID loads a workflow with its steps, ordered by
	// step_order. Returns ErrNotFound if no such workflow exists.
	GetByID(ctx context.Context, id string) (*model.Workflow, error)
	GetByEventID(ctx context.Context, eventID string) (*model.Workflow, error)

	// Update persists changes to a workflow's own columns (name,
	// status, startedAt, completedAt). It does not touch steps --
	// see ReplaceSteps for that.
	Update(ctx context.Context, w *model.Workflow) error

	// ReplaceSteps atomically deletes and re-inserts a workflow's
	// steps. Used only by the edit path (PUT), which the Service
	// layer only permits while the workflow is still pending.
	ReplaceSteps(ctx context.Context, workflowID string, steps []model.WorkflowStep) error

	// Delete removes a workflow. Its steps and events cascade-delete
	// with it at the database level.
	Delete(ctx context.Context, id string) error

	// List returns a page of workflow summaries matching filter,
	// plus the total item count across all pages (for pagination
	// metadata) -- not just the current page's length.
	List(ctx context.Context, filter ListFilter) ([]*model.Workflow, int, error)

	// AppendEvent writes one audit record. Called by the Service
	// layer after every successful state transition.
	AppendEvent(ctx context.Context, e *model.WorkflowEvent) error

	CreateBlueprint(ctx context.Context, blueprint *model.WorkflowBlueprint) error

	GetBlueprintByID(ctx context.Context, blueprintID uuid.UUID) (*model.WorkflowBlueprint, error)

	ListBlueprints(ctx context.Context) ([]*model.WorkflowBlueprint, error)
	UpdateStep(ctx context.Context, step *model.WorkflowStep) error
	SaveResolutionReport(ctx context.Context, workflowID string, report *model.ResolutionReport) error
	GetResolutionReport(ctx context.Context, workflowID string) (*model.ResolutionReport, error)
}

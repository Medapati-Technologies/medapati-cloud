// Package service is the Workflow Service's business-logic layer. It
// owns all state-transition rules and orchestrates the Repository
// (persistence) and EventProducer (NATS) on every operation.
package service

import (
	"context"
	"encoding/json"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/request"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/repository"
)

// WorkflowService is the business-logic contract used by both the
// HTTP controllers and the event consumer.
type WorkflowService interface {
	CreateWorkflow(ctx context.Context, req *request.CreateWorkflowRequest) (*model.Workflow, error)
	GetWorkflow(ctx context.Context, id string) (*model.Workflow, error)
	GenerateResolutionReport(ctx context.Context, id string) (*model.ResolutionReport, error)
	UpdateWorkflow(ctx context.Context, id string, req *request.UpdateWorkflowRequest) (*model.Workflow, error)
	DeleteWorkflow(ctx context.Context, id string) error
	ExecuteWorkflow(ctx context.Context, id string) (*model.Workflow, error)
	PauseWorkflow(ctx context.Context, id string) (*model.Workflow, error)
	ResumeWorkflow(ctx context.Context, id string) (*model.Workflow, error)
	CancelWorkflow(ctx context.Context, id string, reason string) (*model.Workflow, error)
	ListWorkflows(ctx context.Context, filter repository.ListFilter) ([]*model.Workflow, int, error)

	// HandleImpactAssessed is called by the event consumer when an
	// ImpactCalculated/ImpactAssessed event arrives. It creates a workflow from the
	// event payload and runs it through the execution path.
	HandleImpactAssessed(ctx context.Context, payload ImpactAssessedPayload) (*model.Workflow, error)
}

// EventProducer decouples the Service layer from the concrete NATS
// publishing implementation.
type EventProducer interface {
	PublishWorkflowStarted(ctx context.Context, w *model.Workflow) error
	PublishWorkflowCompleted(ctx context.Context, w *model.Workflow) error
}

// ImpactCalculatedPayload is the minimal set of fields the Service
// layer needs from a consumed ImpactCalculated event.
type ImpactAssessedPayload struct {
	EventID          string
	EventType        string
	IncidentID       string
	CorrelationID    string
	TraceID          string
	Severity         string
	BlastRadius      int
	AffectedServices []string
	ImpactSummary    string
	ImpactSnapshot   json.RawMessage
}

package service

import (
	"context"
	"encoding/json"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/request"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/repository"
)

// WorkflowService is the business-logic contract used by both the
// HTTP controllers (internal/controller) and the event consumer
// (internal/events/consumer). Both entry points converge on the same
// methods, so a workflow started manually via the API and one started
// automatically from an ImpactCalculated event run through identical
// state-transition logic -- there is exactly one place that logic
// lives.
type WorkflowService interface {
	CreateWorkflow(ctx context.Context, req *request.CreateWorkflowRequest) (*model.Workflow, error)
	GetWorkflow(ctx context.Context, id string) (*model.Workflow, error)
	UpdateWorkflow(ctx context.Context, id string, req *request.UpdateWorkflowRequest) (*model.Workflow, error)
	DeleteWorkflow(ctx context.Context, id string) error
	ExecuteWorkflow(ctx context.Context, id string) (*model.Workflow, error)
	PauseWorkflow(ctx context.Context, id string) (*model.Workflow, error)
	ResumeWorkflow(ctx context.Context, id string) (*model.Workflow, error)
	CancelWorkflow(ctx context.Context, id string, reason string) (*model.Workflow, error)
	ListWorkflows(ctx context.Context, filter repository.ListFilter) ([]*model.Workflow, int, error)

	// HandleImpactCalculated is called by the event consumer when an
	// ImpactCalculated event arrives. It creates a workflow from the
	// event payload and immediately runs it through the same
	// execution path ExecuteWorkflow uses.
	HandleImpactCalculated(ctx context.Context, payload ImpactCalculatedPayload) (*model.Workflow, error)
}

// EventProducer decouples the Service layer from the concrete NATS
// publishing implementation (built in Step 10). The Service layer
// depends on this interface, not on a NATS client directly.
type EventProducer interface {
	PublishWorkflowStarted(ctx context.Context, w *model.Workflow) error
	PublishWorkflowCompleted(ctx context.Context, w *model.Workflow) error
}

// ImpactCalculatedPayload is the minimal set of fields the Service
// layer needs out of a consumed ImpactCalculated event. It is defined
// here rather than in the events package so that Service has zero
// dependency on event-envelope/NATS machinery -- the Consumer is
// responsible for unmarshaling the wire event and building this
// struct before calling HandleImpactCalculated.
type ImpactCalculatedPayload struct {
	IncidentID       string
	CorrelationID    string
	TraceID          string
	Severity         string
	AffectedServices []string
	ImpactSnapshot   json.RawMessage
}

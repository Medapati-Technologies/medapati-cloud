// Package service is the Workflow Service's business-logic layer. It
// owns all state-transition rules and orchestrates the Repository
// (persistence) and EventProducer (NATS) on every operation.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/request"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/repository"
)

// Sentinel errors the controller layer maps to specific HTTP status
// codes. ErrNotFound is repository.ErrNotFound re-exported so callers
// only need to import this package, not repository, to check it.
var (
	ErrNotFound          = repository.ErrNotFound
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidTransition = errors.New("invalid workflow state transition")
	ErrNotEditable       = errors.New("workflow is not editable in its current state")
	ErrInProgress        = errors.New("workflow is in progress and cannot be deleted")
)

type workflowService struct {
	repo     repository.WorkflowRepository
	producer EventProducer
}

// NewWorkflowService constructs a WorkflowService. producer may be
// nil in tests that don't care about event publishing -- every
// publish call is guarded accordingly.
func NewWorkflowService(repo repository.WorkflowRepository, producer EventProducer) WorkflowService {
	return &workflowService{repo: repo, producer: producer}
}

// CreateWorkflow builds a new pending workflow from a validated
// request. Field-level validation (request.Validate()) is the
// controller's responsibility -- by the time it reaches here, the
// only remaining checks are ones that require domain knowledge (valid
// UUID format).
func (s *workflowService) CreateWorkflow(ctx context.Context, req *request.CreateWorkflowRequest) (*model.Workflow, error) {
	// IncidentID is assigned by incident-service in the shared "inc-"
	// format (Shared Keywords, Variables & Contracts Reference,
	// section 9) -- it is stored and forwarded exactly as received,
	// never parsed or re-validated as a UUID.
	if req.IncidentID == "" {
		return nil, fmt.Errorf("%w: incidentId is required", ErrInvalidInput)
	}
	incidentID := req.IncidentID

	// CorrelationID is only generated here (in the shared "corr-"
	// format) when the caller doesn't supply one -- e.g. a manual,
	// event-chain-less creation. When supplied, it's forwarded as-is,
	// same as incidentId.
	correlationID := req.CorrelationID
	if correlationID == "" {
		correlationID = model.NewCorrelationID()
	}

	triggerSource := req.TriggerSource
	if triggerSource == "" {
		triggerSource = "manual"
	}

	impactSnapshot := req.ImpactSnapshot
	if impactSnapshot == nil {
		impactSnapshot = json.RawMessage(`{}`)
	}

	w := &model.Workflow{
		ID:             model.NewWorkflowID(),
		IncidentID:     incidentID,
		CorrelationID:  correlationID,
		Name:           req.Name,
		Status:         model.WorkflowStatusPending,
		TriggerSource:  triggerSource,
		ImpactSnapshot: impactSnapshot,
		Steps:          stepsFromRequest(req.Steps),
	}

	if err := s.repo.Create(ctx, w); err != nil {
		return nil, fmt.Errorf("service: create workflow: %w", err)
	}
	s.recordEvent(ctx, w.ID, "created", nil)

	return w, nil
}

func (s *workflowService) GetWorkflow(ctx context.Context, id string) (*model.Workflow, error) {
	return s.repo.GetByID(ctx, id)
}

// UpdateWorkflow replaces a workflow's name and step plan. Only legal
// while the workflow is still pending -- model.Workflow.IsEditable()
// is the single source of truth for that rule.
func (s *workflowService) UpdateWorkflow(ctx context.Context, id string, req *request.UpdateWorkflowRequest) (*model.Workflow, error) {
	w, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !w.IsEditable() {
		return nil, fmt.Errorf("%w: workflow is in %q state", ErrNotEditable, w.Status)
	}

	w.Name = req.Name
	steps := stepsFromRequest(req.Steps)

	if err := s.repo.ReplaceSteps(ctx, id, steps); err != nil {
		return nil, fmt.Errorf("service: replace steps: %w", err)
	}
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, fmt.Errorf("service: update workflow: %w", err)
	}
	w.Steps = steps
	s.recordEvent(ctx, id, "updated", nil)

	return w, nil
}

// DeleteWorkflow removes a workflow, refusing to do so while it is
// actively running or paused -- model.Workflow.IsDeletable() enforces
// this ("cancel it first").
func (s *workflowService) DeleteWorkflow(ctx context.Context, id string) error {
	w, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if !w.IsDeletable() {
		return fmt.Errorf("%w: workflow is %q", ErrInProgress, w.Status)
	}
	return s.repo.Delete(ctx, id)
}

// ExecuteWorkflow transitions a workflow to running and publishes
// WorkflowStarted, then immediately completes it.
//
// ASSUMPTION (Sprint 03 scaffold): Medapati Cloud does not yet have a
// real step-execution engine. Recovery Service -- which performs the
// actual recovery actions a workflow's steps describe -- is being
// built in parallel by the same team and is out of scope here. Per
// the Sprint 03 Definition of Done ("business logic may remain
// minimal where appropriate"), Workflow Service's job in this
// foundational implementation is to *dispatch*: record the plan,
// publish WorkflowStarted so Recovery Service can react, and mark its
// own orchestration work done. It does not wait for Recovery's
// real-world outcome -- that is what Validation Service checks
// downstream, consuming RecoveryCompleted. Replacing this synchronous
// placeholder with a real async, possibly long-running step executor
// (where Pause/Resume become meaningful mid-flight) is expected
// Sprint 04 work; the state machine and API already support it.
func (s *workflowService) ExecuteWorkflow(ctx context.Context, id string) (*model.Workflow, error) {
	w, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := w.TransitionTo(model.WorkflowStatusRunning); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidTransition, err)
	}

	now := time.Now().UTC()
	w.StartedAt = &now
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, fmt.Errorf("service: update workflow: %w", err)
	}
	s.recordEvent(ctx, id, "started", nil)
	s.publishStarted(ctx, w)

	return s.executeSteps(ctx, w)
}
func (s *workflowService) executeSteps(ctx context.Context, w *model.Workflow) (*model.Workflow, error) {
	for i := range w.Steps {
		step := &w.Steps[i]

		now := time.Now().UTC()
		step.StartedAt = &now
		step.Status = model.StepStatusRunning

		if err := s.repo.UpdateStep(ctx, step); err != nil {
			return nil, err
		}

		// Execute the recovery action.
		if err := s.executeRecoveryAction(ctx, step); err != nil {
			step.Status = model.StepStatusFailed

			failed := time.Now().UTC()
			step.CompletedAt = &failed

			_ = s.repo.UpdateStep(ctx, step)

			return s.completeWorkflow(ctx, w, model.WorkflowStatusFailed, nil)
		}

		completed := time.Now().UTC()
		step.CompletedAt = &completed
		step.Status = model.StepStatusCompleted

		if err := s.repo.UpdateStep(ctx, step); err != nil {
			return nil, err
		}
	}

	return s.completeWorkflow(ctx, w, model.WorkflowStatusCompleted, nil)
}
func (s *workflowService) executeRecoveryAction(ctx context.Context, step *model.WorkflowStep) error {
	if step.ActionType == "" {
		return fmt.Errorf("workflow: recovery action type is required")
	}

	step.Output = json.RawMessage(`{"status":"simulated","message":"recovery action executed"}`)
	return nil
}

// PauseWorkflow moves a running workflow to paused.
func (s *workflowService) PauseWorkflow(ctx context.Context, id string) (*model.Workflow, error) {
	return s.transition(ctx, id, model.WorkflowStatusPaused, "paused", nil)
}

// ResumeWorkflow moves a paused workflow back to running.
func (s *workflowService) ResumeWorkflow(ctx context.Context, id string) (*model.Workflow, error) {
	return s.transition(ctx, id, model.WorkflowStatusRunning, "resumed", nil)
}

// CancelWorkflow moves a workflow to cancelled from any non-terminal
// state and, since cancelled is itself terminal, publishes
// WorkflowCompleted with status "cancelled" -- Replay and any other
// listener should learn about cancellation the same way it learns
// about normal completion.
func (s *workflowService) CancelWorkflow(ctx context.Context, id string, reason string) (*model.Workflow, error) {
	w, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := w.TransitionTo(model.WorkflowStatusCancelled); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidTransition, err)
	}

	now := time.Now().UTC()
	w.CompletedAt = &now
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, fmt.Errorf("service: update workflow: %w", err)
	}

	payload, _ := json.Marshal(map[string]string{"reason": reason})
	s.recordEvent(ctx, id, "cancelled", payload)
	s.publishCompleted(ctx, w)

	return w, nil
}

func (s *workflowService) ListWorkflows(ctx context.Context, filter repository.ListFilter) ([]*model.Workflow, int, error) {
	return s.repo.List(ctx, filter)
}

// HandleImpactCalculated is the event-driven counterpart to
// CreateWorkflow + ExecuteWorkflow, called by the NATS consumer. It
// builds a default single-service-per-step plan from the impact
// payload -- see buildDefaultSteps for the assumption behind that
// shape -- then runs the exact same execution path a manual API call
// would use.
func (s *workflowService) HandleImpactCalculated(ctx context.Context, payload ImpactCalculatedPayload) (*model.Workflow, error) {
	impactSnapshot := payload.ImpactSnapshot
	if impactSnapshot == nil {
		impactSnapshot = json.RawMessage(`{}`)
	}

	w := &model.Workflow{
		ID:             model.NewWorkflowID(),
		IncidentID:     payload.IncidentID,
		CorrelationID:  payload.CorrelationID,
		Name:           fmt.Sprintf("Auto-response for incident %s", payload.IncidentID),
		Status:         model.WorkflowStatusPending,
		TriggerSource:  "events.impact",
		ImpactSnapshot: impactSnapshot,
		Steps:          buildDefaultSteps(payload),
	}

	if err := s.repo.Create(ctx, w); err != nil {
		return nil, fmt.Errorf("service: create workflow from impact event: %w", err)
	}
	s.recordEvent(ctx, w.ID, "created", nil)

	return s.ExecuteWorkflow(ctx, w.ID)
}

// -- internal helpers --------------------------------------------------

// transition is the shared implementation behind Pause and Resume:
// load, attempt a state-machine transition, persist, record the
// audit event. Execute and Cancel have slightly different side
// effects (timestamps, event publishing) so they are not routed
// through this helper.
// GenerateResolutionReport creates a detailed technical
// Plan of Action for the incident.
func (s *workflowService) GenerateResolutionReport(
	ctx context.Context,
	id string,
) (*model.ResolutionReport, error) {

	w, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	impact := map[string]interface{}{}

	if len(w.ImpactSnapshot) > 0 {
		if err := json.Unmarshal(w.ImpactSnapshot, &impact); err != nil {
			return nil, fmt.Errorf(
				"service: decode impact snapshot: %w",
				err,
			)
		}
	}

	severity := "unknown"
	affectedServices := []string{}

	if value, ok := impact["severity"].(string); ok && value != "" {
		severity = value
	}

	if services, ok := impact["affectedServices"].([]interface{}); ok {
		for _, service := range services {
			if name, ok := service.(string); ok {
				affectedServices = append(affectedServices, name)
			}
		}
	}

	impactDetails := map[string]interface{}{
		"severity":         severity,
		"impact":           impact["impact"],
		"affectedServices": affectedServices,
	}

	recommendedResponse := "Assess the incident impact, restore the affected service through the Recovery Service, verify service health and connectivity, and validate the resolution before closing the incident."

	if len(affectedServices) > 0 {
		recommendedResponse = fmt.Sprintf(
			"Prioritize recovery of the affected services (%s), verify their health and connectivity, and complete validation before closing the incident.",
			joinStrings(affectedServices),
		)
	}

	planOfAction := []model.POAStep{
		{
			StepOrder:      1,
			Action:         "Assess incident impact",
			Description:    "Review the reported severity, impact details, and affected services to establish the scope of the incident.",
			Target:         affectedServices,
			Reason:         "The impact assessment determines the recovery priority.",
			ExpectedResult: "The affected services and incident scope are clearly identified.",
			Status:         model.StepStatusPending,
		},
		{
			StepOrder:      2,
			Action:         "Execute recovery action",
			Description:    "Trigger the configured recovery action through the Recovery Service for the affected service.",
			Target:         affectedServices,
			Reason:         "The affected service must be restored before downstream validation.",
			ExpectedResult: "The affected service is restored and available.",
			Status:         model.StepStatusPending,
		},
		{
			StepOrder:      3,
			Action:         "Verify recovered service health",
			Description:    "Check the health and availability of the recovered service after recovery.",
			Target:         affectedServices,
			Reason:         "Recovery must be confirmed by service health verification.",
			ExpectedResult: "The recovered service reports a healthy operational state.",
			Status:         model.StepStatusPending,
		},
		{
			StepOrder:      4,
			Action:         "Verify Workflow connectivity",
			Description:    "Confirm that Workflow can communicate with the recovered dependency and perform required operations.",
			Target:         "workflow",
			Reason:         "Dependency recovery must be followed by Workflow connectivity verification.",
			ExpectedResult: "Workflow successfully communicates with the recovered dependency.",
			Status:         model.StepStatusPending,
		},
		{
			StepOrder:      5,
			Action:         "Validate incident resolution",
			Description:    "Run the required validation checks and confirm that the original incident condition is no longer present.",
			Target:         w.IncidentID,
			Reason:         "Validation prevents premature incident closure.",
			ExpectedResult: "All required validation checks pass and the incident is ready for closure.",
			Status:         model.StepStatusPending,
		},
	}

	expectedOutcome := "The affected service is restored, Workflow connectivity is verified, validation checks pass, and the incident is confirmed as resolved."

	summary := fmt.Sprintf(
		"%s-severity incident affecting %s. The Plan of Action covers impact assessment, recovery, service-health verification, Workflow connectivity verification, and final resolution validation.",
		severity,
		joinStrings(affectedServices),
	)

	return &model.ResolutionReport{
		WorkflowID:          w.ID,
		IncidentID:          w.IncidentID,
		CorrelationID:       w.CorrelationID,
		WorkflowName:        w.Name,
		Status:              w.Status,
		TriggerSource:       w.TriggerSource,
		ImpactDetails:       impactDetails,
		RecommendedResponse: recommendedResponse,
		PlanOfAction:        planOfAction,
		ExpectedOutcome:     expectedOutcome,
		Summary:             summary,
		StartedAt:           w.StartedAt,
		CompletedAt:         w.CompletedAt,
	}, nil
}

func joinStrings(values []string) string {
	if len(values) == 0 {
		return "the affected service"
	}

	result := values[0]

	for i := 1; i < len(values); i++ {
		result += ", " + values[i]
	}

	return result
}
func (s *workflowService) transition(ctx context.Context, id string, target model.WorkflowStatus, eventType string, payload json.RawMessage) (*model.Workflow, error) {
	w, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := w.TransitionTo(target); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidTransition, err)
	}
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, fmt.Errorf("service: update workflow: %w", err)
	}
	s.recordEvent(ctx, id, eventType, payload)
	return w, nil
}

// completeWorkflow finalizes a workflow (normally to "completed"),
// records the audit event, and publishes WorkflowCompleted.
func (s *workflowService) completeWorkflow(ctx context.Context, w *model.Workflow, target model.WorkflowStatus, payload json.RawMessage) (*model.Workflow, error) {
	if err := w.TransitionTo(target); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidTransition, err)
	}
	now := time.Now().UTC()
	w.CompletedAt = &now
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, fmt.Errorf("service: update workflow: %w", err)
	}
	s.recordEvent(ctx, w.ID, string(target), payload)
	s.publishCompleted(ctx, w)
	return w, nil
}

// recordEvent writes an audit row. A failure here is logged, not
// returned -- the primary state transition has already succeeded and
// been persisted; losing an audit entry should not roll back or fail
// an otherwise-successful operation, but it must be visible in logs
// per "Observable By Default".
func (s *workflowService) recordEvent(ctx context.Context, workflowID string, eventType string, payload json.RawMessage) {
	if payload == nil {
		payload = json.RawMessage(`{}`)
	}
	event := &model.WorkflowEvent{WorkflowID: workflowID, EventType: eventType, Payload: payload}
	if err := s.repo.AppendEvent(ctx, event); err != nil {
		log.Printf("workflow-service: failed to record audit event %q for workflow %s: %v", eventType, workflowID, err)
	}
}

// publishStarted and publishCompleted guard against a nil producer
// (used in unit tests) and log-not-fail on publish errors -- an event
// bus hiccup should not roll back a state transition that already
// succeeded in the database. This is a deliberate at-least-once /
// best-effort tradeoff appropriate for a local-first MVP; a
// production system would use an outbox pattern instead.
func (s *workflowService) publishStarted(ctx context.Context, w *model.Workflow) {
	if s.producer == nil {
		return
	}
	if err := s.producer.PublishWorkflowStarted(ctx, w); err != nil {
		log.Printf("workflow-service: failed to publish WorkflowStarted for %s: %v", w.ID, err)
	}
}

func (s *workflowService) publishCompleted(ctx context.Context, w *model.Workflow) {
	if s.producer == nil {
		return
	}
	if err := s.producer.PublishWorkflowCompleted(ctx, w); err != nil {
		log.Printf("workflow-service: failed to publish WorkflowCompleted for %s: %v", w.ID, err)
	}
}

// stepsFromRequest converts request DTOs into domain steps.
func stepsFromRequest(reqSteps []request.StepRequest) []model.WorkflowStep {
	steps := make([]model.WorkflowStep, 0, len(reqSteps))
	for _, sr := range reqSteps {
		input := sr.Input
		if input == nil {
			input = json.RawMessage(`{}`)
		}
		steps = append(steps, model.WorkflowStep{
			StepOrder:  sr.StepOrder,
			ActionType: sr.ActionType,
			Status:     model.StepStatusPending,
			Input:      input,
		})
	}
	return steps
}

// buildDefaultSteps derives a workflow plan from an ImpactCalculated
// payload.
//
// ASSUMPTION: neither the Blueprint nor the sprint plans specify what
// a workflow's plan should concretely contain. In the absence of a
// rules engine (out of scope until Sprint 04), the default plan is
// one trigger_recovery step per affected service, targeting a service
// restart -- the simplest action in the Sprint 00 Recovery Action
// Catalog ("Restart Service"). If no affected services are present on
// the event, a single generic step is created so the workflow is
// never empty.
func buildDefaultSteps(payload ImpactCalculatedPayload) []model.WorkflowStep {
	if len(payload.AffectedServices) == 0 {
		return []model.WorkflowStep{{
			StepOrder:  1,
			ActionType: "trigger_recovery",
			Status:     model.StepStatusPending,
			Input:      json.RawMessage(`{}`),
		}}
	}

	steps := make([]model.WorkflowStep, 0, len(payload.AffectedServices))
	for i, svc := range payload.AffectedServices {
		input, _ := json.Marshal(map[string]string{"action": "restart_service", "target": svc})
		steps = append(steps, model.WorkflowStep{
			StepOrder:  i + 1,
			ActionType: "trigger_recovery",
			Status:     model.StepStatusPending,
			Input:      input,
		})
	}
	return steps
}

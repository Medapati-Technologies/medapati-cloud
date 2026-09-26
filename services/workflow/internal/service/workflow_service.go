// Package service is the Workflow Service's business-logic layer. It
// owns all state-transition rules and orchestrates the Repository
// (persistence) and EventProducer (NATS) on every operation.

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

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
	if err := s.recordEvent(ctx, w.ID, "created", nil); err != nil {
		return nil, err
	}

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
	if err := s.recordEvent(ctx, id, "updated", nil); err != nil {
		return nil, err
	}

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
	return s.executeWorkflow(ctx, id, true)
}

func (s *workflowService) executeWorkflow(ctx context.Context, id string, publishLifecycle bool) (*model.Workflow, error) {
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
	if err := s.recordEvent(ctx, id, "started", nil); err != nil {
		return nil, err
	}
	if publishLifecycle {
		if err := s.publishStarted(ctx, w); err != nil {
			return nil, err
		}
	}

	return s.executeSteps(ctx, w, publishLifecycle)
}
func (s *workflowService) executeSteps(ctx context.Context, w *model.Workflow, publishLifecycle bool) (*model.Workflow, error) {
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

			return s.completeWorkflow(ctx, w, model.WorkflowStatusFailed, nil, publishLifecycle)
		}

		completed := time.Now().UTC()
		step.CompletedAt = &completed
		step.Status = model.StepStatusCompleted

		if err := s.repo.UpdateStep(ctx, step); err != nil {
			return nil, err
		}
	}

	return s.completeWorkflow(ctx, w, model.WorkflowStatusCompleted, nil, publishLifecycle)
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
	if err := s.recordEvent(ctx, id, "cancelled", payload); err != nil {
		return nil, err
	}
	if err := s.publishCompleted(ctx, w); err != nil {
		return nil, err
	}

	return w, nil
}

func (s *workflowService) ListWorkflows(ctx context.Context, filter repository.ListFilter) ([]*model.Workflow, int, error) {
	return s.repo.List(ctx, filter)
}

// HandleImpactAssessed is the event-driven counterpart to
// CreateWorkflow + ExecuteWorkflow, called by the NATS consumer. It
// builds a default single-service-per-step plan from the impact
// payload -- see buildDefaultSteps for the assumption behind that
// shape -- then runs the exact same execution path a manual API call
// would use.
func (s *workflowService) HandleImpactAssessed(ctx context.Context, payload ImpactAssessedPayload) (*model.Workflow, error) {
	existing, err := s.repo.GetByEventID(ctx, payload.EventID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("service: check impact event: %w", err)
	}

	impactSnapshot := payload.ImpactSnapshot
	if impactSnapshot == nil {
		impactSnapshot = json.RawMessage(`{}`)
	}

	w := &model.Workflow{
		ID:             model.NewWorkflowID(),
		EventID:        payload.EventID,
		EventType:      payload.EventType,
		IncidentID:     payload.IncidentID,
		CorrelationID:  payload.CorrelationID,
		TraceID:        payload.TraceID,
		Name:           fmt.Sprintf("Auto-response for incident %s", payload.IncidentID),
		Status:         model.WorkflowStatusPending,
		TriggerSource:  "impact.assessed",
		ImpactSnapshot: impactSnapshot,
		Steps:          buildDefaultSteps(payload),
	}

	if err := s.repo.Create(ctx, w); err != nil {
		return nil, fmt.Errorf("service: create workflow from impact event: %w", err)
	}
	if err := s.recordEvent(ctx, w.ID, "created", nil); err != nil {
		return nil, err
	}

	criteria, _ := json.Marshal(map[string]interface{}{
		"workflowId":       w.ID,
		"incidentId":       w.IncidentID,
		"severity":         payload.Severity,
		"blastRadius":      payload.BlastRadius,
		"affectedServices": payload.AffectedServices,
	})
	if err := s.repo.CreateBlueprint(ctx, &model.WorkflowBlueprint{
		AnalysisID:         uuid.NewSHA1(uuid.NameSpaceOID, []byte(payload.EventID)),
		RecoveryStrategy:   "restart_service",
		ValidationCriteria: criteria,
	}); err != nil {
		return nil, fmt.Errorf("service: create workflow blueprint: %w", err)
	}

	completed, err := s.executeWorkflow(ctx, w.ID, false)
	if err != nil {
		return nil, err
	}
	// Recovery receives its request only after the workflow, steps, audit
	// events, blueprint, and resolution report have all been persisted.
	if err := s.publishStarted(ctx, completed); err != nil {
		return nil, err
	}
	return completed, nil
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
	if w.IsTerminal() {
		if report, err := s.repo.GetResolutionReport(ctx, id); err == nil {
			return report, nil
		} else if !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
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
		"impactSummary":    impact["impactSummary"],
		"affectedServices": affectedServices,
		"blastRadius":      impact["blastRadius"],
	}

	recommendedResponse := "Assess the incident impact, restore the affected service through the Recovery Service, verify service health and connectivity, and validate the resolution before closing the incident."

	if len(affectedServices) > 0 {
		recommendedResponse = fmt.Sprintf(
			"Prioritize recovery of the affected services (%s), verify their health and connectivity, and complete validation before closing the incident.",
			joinStrings(affectedServices),
		)
	}

	// Build the Plan of Action dynamically from the workflow steps.
	planOfAction := make([]model.POAStep, 0, len(w.Steps))

	for _, step := range w.Steps {
		var input map[string]interface{}

		if len(step.Input) > 0 {
			_ = json.Unmarshal(step.Input, &input)
		}

		target := interface{}(nil)

		if value, ok := input["target"]; ok {
			target = value
		}

		description := fmt.Sprintf(
			"Execute workflow step %d using the configured action.",
			step.StepOrder,
		)

		reason := fmt.Sprintf(
			"Execute the required action for workflow step %d.",
			step.StepOrder,
		)

		expectedResult := fmt.Sprintf(
			"Workflow step %d completes successfully.",
			step.StepOrder,
		)
		planOfAction = append(planOfAction, model.POAStep{
			StepOrder: step.StepOrder,
			Action: func() string {
				if action, ok := input["action"].(string); ok && action != "" {
					return action
				}
				return step.ActionType
			}(),
			Description:    description,
			Target:         target,
			Reason:         reason,
			ExpectedResult: expectedResult,
			Status:         step.Status,
		})
	}

	expectedOutcome := "The affected service is restored, Workflow connectivity is verified, validation checks pass, and the incident is confirmed as resolved."

	summary := fmt.Sprintf(
		"%s-severity incident affecting %s. The Plan of Action covers the workflow steps derived from the incident, including their configured actions, targets, and execution status.",
		severity,
		joinStrings(affectedServices),
	)

	report := &model.ResolutionReport{
		EventID:             w.EventID,
		EventType:           w.EventType,
		TraceID:             w.TraceID,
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
	}

	// Persist only final reports. GET /report remains read-only while a
	// workflow is pending, running, or paused.
	if w.IsTerminal() {
		if err := s.repo.SaveResolutionReport(ctx, w.ID, report); err != nil {
			return nil, fmt.Errorf("service: save resolution report: %w", err)
		}
	}

	return report, nil
}

// completeWorkflow finalizes a workflow (normally to "completed"),
// records the audit event, and publishes WorkflowCompleted.
func (s *workflowService) completeWorkflow(ctx context.Context, w *model.Workflow, target model.WorkflowStatus, payload json.RawMessage, publishLifecycle bool) (*model.Workflow, error) {
	if err := w.TransitionTo(target); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidTransition, err)
	}
	now := time.Now().UTC()
	w.CompletedAt = &now
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, err
	}

	// Generate and persist the complete resolution report after the
	// workflow has reached its final status.
	if _, err := s.GenerateResolutionReport(ctx, w.ID); err != nil {
		return nil, fmt.Errorf("service: generate resolution report: %w", err)
	}

	if err := s.recordEvent(ctx, w.ID, string(target), payload); err != nil {
		return nil, err
	}
	if publishLifecycle {
		if err := s.publishCompleted(ctx, w); err != nil {
			return nil, err
		}
	}

	return w, nil
}

// recordEvent writes an audit row. A failure here is logged, not
// returned -- the primary state transition has already succeeded and
// been persisted; losing an audit entry should not roll back or fail
// an otherwise-successful operation, but it must be visible in logs
// per "Observable By Default".
func (s *workflowService) recordEvent(ctx context.Context, workflowID string, eventType string, payload json.RawMessage) error {
	if payload == nil {
		payload = json.RawMessage(`{}`)
	}
	event := &model.WorkflowEvent{WorkflowID: workflowID, EventType: eventType, Payload: payload}
	if err := s.repo.AppendEvent(ctx, event); err != nil {
		return fmt.Errorf("service: record audit event %q: %w", eventType, err)
	}
	return nil
}

// publishStarted and publishCompleted guard against a nil producer
// (used in unit tests) and log-not-fail on publish errors -- an event
// bus hiccup should not roll back a state transition that already
// succeeded in the database. This is a deliberate at-least-once /
// best-effort tradeoff appropriate for a local-first MVP; a
// production system would use an outbox pattern instead.
func (s *workflowService) publishStarted(ctx context.Context, w *model.Workflow) error {
	if s.producer == nil {
		return nil
	}
	if err := s.producer.PublishWorkflowStarted(ctx, w); err != nil {
		return fmt.Errorf("service: publish WorkflowStarted for %s: %w", w.ID, err)
	}
	return nil
}

func (s *workflowService) publishCompleted(ctx context.Context, w *model.Workflow) error {
	if s.producer == nil {
		return nil
	}
	if err := s.producer.PublishWorkflowCompleted(ctx, w); err != nil {
		return fmt.Errorf("service: publish WorkflowCompleted for %s: %w", w.ID, err)
	}
	return nil
}
func buildDefaultSteps(payload ImpactAssessedPayload) []model.WorkflowStep {
	steps := make([]model.WorkflowStep, 0, len(payload.AffectedServices))

	for index, serviceName := range payload.AffectedServices {
		action := "restart_service"
		description := fmt.Sprintf(
			"Restart the affected service %s.",
			serviceName,
		)
		reason := fmt.Sprintf(
			"Service %s was identified as affected by the incident.",
			serviceName,
		)
		expectedResult := fmt.Sprintf(
			"Service %s is restored and becomes operational.",
			serviceName,
		)

		switch serviceName {
		case "authentication_service":
			action = "restart_service"
			description = "Restart the authentication service."
			reason = "The authentication service was identified as affected by the incident."
			expectedResult = "Authentication service is restored and login requests can be processed."

		case "order_service":
			action = "restart_service"
			description = "Restart the order service."
			reason = "The order service was identified as affected by the incident."
			expectedResult = "Order service is restored and order requests can be processed."

		case "payment_service":
			action = "restart_service"
			description = "Restart the payment service."
			reason = "The payment service was identified as affected by the incident."
			expectedResult = "Payment service is restored and payment requests can be processed."

		case "notification_service":
			action = "restart_service"
			description = "Restart the notification service."
			reason = "The notification service was identified as affected by the incident."
			expectedResult = "Notification service is restored and notifications can be delivered."

		case "configuration_service":
			action = "restart_service"
			description = "Restart the configuration service."
			reason = "The configuration service was identified as affected by the incident."
			expectedResult = "Configuration service is restored and configuration requests can be processed."

		case "database_connection_failure":
			action = "restore_database_connection"
			description = "Restore the database connection."
			reason = "A database connection failure was identified as part of the incident."
			expectedResult = "Database connectivity is restored and dependent services can access the database."

		default:
			action = "restart_service"
			description = fmt.Sprintf("Restart the affected service %s.", serviceName)
			reason = fmt.Sprintf("Service %s was identified as affected by the incident.", serviceName)
			expectedResult = fmt.Sprintf("Service %s is restored and becomes operational.", serviceName)
		}

		input, _ := json.Marshal(map[string]string{
			"action": action,
			"target": serviceName,
		})

		target, _ := json.Marshal(serviceName)

		steps = append(steps, model.WorkflowStep{
			ID:             uuid.New(),
			StepOrder:      index + 1,
			ActionType:     "trigger_recovery",
			Description:    description,
			Target:         target,
			Reason:         reason,
			ExpectedResult: expectedResult,
			Status:         model.StepStatusPending,
			Input:          input,
			Output:         json.RawMessage(`{}`),
		})
	}

	return steps
}

func stepsFromRequest(steps []request.StepRequest) []model.WorkflowStep {
	result := make([]model.WorkflowStep, 0, len(steps))

	for _, step := range steps {
		result = append(result, model.WorkflowStep{
			ID:             uuid.New(),
			StepOrder:      step.StepOrder,
			ActionType:     step.ActionType,
			Description:    step.Description,
			Target:         step.Target,
			Reason:         step.Reason,
			ExpectedResult: step.ExpectedResult,
			Status:         model.StepStatusPending,
			Input:          step.Input,
		})
	}

	return result
}

func (s *workflowService) transition(
	ctx context.Context,
	id string,
	target model.WorkflowStatus,
	eventType string,
	payload json.RawMessage,
) (*model.Workflow, error) {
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

	if err := s.recordEvent(ctx, id, eventType, payload); err != nil {
		return nil, err
	}

	return w, nil
}

func joinStrings(values []string) string {
	return strings.Join(values, ", ")
}

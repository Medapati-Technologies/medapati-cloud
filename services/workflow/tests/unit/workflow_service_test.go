package unit_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/request"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/repository"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"
)

func newTestService() (service.WorkflowService, *mockRepository, *mockProducer) {
	repo := newMockRepository()
	producer := &mockProducer{}
	return service.NewWorkflowService(repo, producer), repo, producer
}

func TestCreateWorkflow_Success(t *testing.T) {
	svc, _, _ := newTestService()

	req := &request.CreateWorkflowRequest{
		IncidentID: "inc-" + uuid.New().String(),
		Name:       "Test workflow",
		Steps: []request.StepRequest{
			{StepOrder: 1, ActionType: "trigger_recovery"},
		},
	}

	wf, err := svc.CreateWorkflow(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if wf.Status != model.WorkflowStatusPending {
		t.Errorf("status = %s, want pending", wf.Status)
	}
	if wf.TriggerSource != "manual" {
		t.Errorf("triggerSource = %s, want manual (default)", wf.TriggerSource)
	}
	if len(wf.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(wf.Steps))
	}
}

func TestCreateWorkflow_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestService()

	// incidentId is a shared, cross-service ID string (the "inc-"
	// format), not a UUID, so the only thing Service still validates
	// is that it's present -- not its shape.
	req := &request.CreateWorkflowRequest{IncidentID: "", Name: "Test"}
	_, err := svc.CreateWorkflow(context.Background(), req)

	if !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestExecuteWorkflow_HappyPath(t *testing.T) {
	svc, repo, producer := newTestService()

	wf := &model.Workflow{
		ID:            model.NewWorkflowID(),
		IncidentID:    "inc-" + uuid.New().String(),
		CorrelationID: model.NewCorrelationID(),
		Name:          "Test workflow",
		Status:        model.WorkflowStatusPending,
		Steps:         []model.WorkflowStep{{StepOrder: 1, ActionType: "trigger_recovery", Status: model.StepStatusPending}},
	}
	repo.seed(wf)

	result, err := svc.ExecuteWorkflow(context.Background(), wf.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Per the documented Sprint 03 scaffold behavior, execution
	// synchronously completes -- see workflow_service.go's
	// ExecuteWorkflow doc comment for the reasoning.
	if result.Status != model.WorkflowStatusCompleted {
		t.Errorf("status = %s, want completed", result.Status)
	}
	if result.StartedAt == nil {
		t.Error("startedAt should be set")
	}
	if result.CompletedAt == nil {
		t.Error("completedAt should be set")
	}

	if len(producer.startedCalls) != 1 {
		t.Errorf("expected exactly 1 WorkflowStarted publish, got %d", len(producer.startedCalls))
	}
	if len(producer.completedCalls) != 1 {
		t.Errorf("expected exactly 1 WorkflowCompleted publish, got %d", len(producer.completedCalls))
	}
	if len(producer.completedCalls) == 1 && producer.completedCalls[0].Status != model.WorkflowStatusCompleted {
		t.Errorf("published completed status = %s, want completed", producer.completedCalls[0].Status)
	}
}

func TestExecuteWorkflow_InvalidTransition(t *testing.T) {
	svc, repo, _ := newTestService()

	wf := &model.Workflow{
		ID:     model.NewWorkflowID(),
		Status: model.WorkflowStatusCompleted, // terminal: cannot execute again
	}
	repo.seed(wf)

	_, err := svc.ExecuteWorkflow(context.Background(), wf.ID)
	if !errors.Is(err, service.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestExecuteWorkflow_NotFound(t *testing.T) {
	svc, _, _ := newTestService()

	_, err := svc.ExecuteWorkflow(context.Background(), model.NewWorkflowID())
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestPauseAndResumeWorkflow(t *testing.T) {
	svc, repo, _ := newTestService()

	wf := &model.Workflow{ID: model.NewWorkflowID(), Status: model.WorkflowStatusRunning}
	repo.seed(wf)

	paused, err := svc.PauseWorkflow(context.Background(), wf.ID)
	if err != nil {
		t.Fatalf("pause: unexpected error: %v", err)
	}
	if paused.Status != model.WorkflowStatusPaused {
		t.Errorf("status after pause = %s, want paused", paused.Status)
	}

	resumed, err := svc.ResumeWorkflow(context.Background(), wf.ID)
	if err != nil {
		t.Fatalf("resume: unexpected error: %v", err)
	}
	if resumed.Status != model.WorkflowStatusRunning {
		t.Errorf("status after resume = %s, want running", resumed.Status)
	}
}

func TestCancelWorkflow_PublishesCompletedWithCancelledStatus(t *testing.T) {
	svc, repo, producer := newTestService()

	wf := &model.Workflow{ID: model.NewWorkflowID(), Status: model.WorkflowStatusRunning}
	repo.seed(wf)

	result, err := svc.CancelWorkflow(context.Background(), wf.ID, "operator aborted")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != model.WorkflowStatusCancelled {
		t.Errorf("status = %s, want cancelled", result.Status)
	}
	if len(producer.completedCalls) != 1 {
		t.Fatalf("expected 1 WorkflowCompleted publish for cancellation, got %d", len(producer.completedCalls))
	}
	if producer.completedCalls[0].Status != model.WorkflowStatusCancelled {
		t.Errorf("published status = %s, want cancelled", producer.completedCalls[0].Status)
	}

	// The cancellation reason should have made it into the audit trail.
	found := false
	for _, e := range repo.events {
		if e.EventType == "cancelled" {
			var payload map[string]string
			_ = json.Unmarshal(e.Payload, &payload)
			if payload["reason"] == "operator aborted" {
				found = true
			}
		}
	}
	if !found {
		t.Error("expected a 'cancelled' audit event containing the cancellation reason")
	}
}

func TestDeleteWorkflow_BlockedWhileRunning(t *testing.T) {
	svc, repo, _ := newTestService()

	wf := &model.Workflow{ID: model.NewWorkflowID(), Status: model.WorkflowStatusRunning}
	repo.seed(wf)

	err := svc.DeleteWorkflow(context.Background(), wf.ID)
	if !errors.Is(err, service.ErrInProgress) {
		t.Fatalf("expected ErrInProgress, got %v", err)
	}
}

func TestUpdateWorkflow_BlockedWhenNotPending(t *testing.T) {
	svc, repo, _ := newTestService()

	wf := &model.Workflow{ID: model.NewWorkflowID(), Status: model.WorkflowStatusRunning}
	repo.seed(wf)

	_, err := svc.UpdateWorkflow(context.Background(), wf.ID, &request.UpdateWorkflowRequest{Name: "New name"})
	if !errors.Is(err, service.ErrNotEditable) {
		t.Fatalf("expected ErrNotEditable, got %v", err)
	}
}

func TestHandleImpactAssessed_CreatesPersistsThenPublishesWorkflow(t *testing.T) {
	svc, repo, producer := newTestService()

	payload := service.ImpactAssessedPayload{
		EventID:          "evt-impact-test",
		EventType:        "ImpactCalculated",
		IncidentID:       "inc-" + uuid.New().String(),
		CorrelationID:    model.NewCorrelationID(),
		Severity:         "high",
		AffectedServices: []string{"checkout-service", "payments-service"},
	}

	wf, err := svc.HandleImpactAssessed(context.Background(), payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if wf.IncidentID != payload.IncidentID {
		t.Errorf("incidentId mismatch")
	}
	if wf.CorrelationID != payload.CorrelationID {
		t.Errorf("correlationId was not inherited from the event -- this would break Replay's timeline reconstruction")
	}
	if wf.TriggerSource != "impact.assessed" {
		t.Errorf("triggerSource = %s, want impact.assessed", wf.TriggerSource)
	}
	// One trigger_recovery step per affected service, per
	// buildDefaultSteps' documented assumption.
	if len(wf.Steps) != len(payload.AffectedServices) {
		t.Errorf("expected %d steps (one per affected service), got %d", len(payload.AffectedServices), len(wf.Steps))
	}
	if wf.Status != model.WorkflowStatusCompleted {
		t.Errorf("status = %s, want completed (auto-executed)", wf.Status)
	}

	if len(producer.startedCalls) != 1 {
		t.Errorf("expected WorkflowStarted to be published once, got %d", len(producer.startedCalls))
	}
	if _, ok := repo.workflows[wf.ID]; !ok {
		t.Error("workflow should have been persisted")
	}
}

func TestHandleImpactAssessed_DuplicateEventIsIgnored(t *testing.T) {
	svc, repo, producer := newTestService()
	payload := service.ImpactAssessedPayload{
		EventID:          "evt-duplicate",
		EventType:        "ImpactCalculated",
		IncidentID:       "INC-duplicate",
		CorrelationID:    "corr-duplicate",
		TraceID:          "trace-duplicate",
		AffectedServices: []string{"notification_service"},
	}

	first, err := svc.HandleImpactAssessed(context.Background(), payload)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.HandleImpactAssessed(context.Background(), payload)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || len(repo.workflows) != 1 || len(producer.startedCalls) != 1 {
		t.Fatalf("duplicate was reprocessed: first=%s second=%s workflows=%d publications=%d", first.ID, second.ID, len(repo.workflows), len(producer.startedCalls))
	}
}

func TestGenerateResolutionReport_DoesNotPersistPendingSnapshot(t *testing.T) {
	svc, repo, _ := newTestService()
	wf := &model.Workflow{
		ID:             model.NewWorkflowID(),
		IncidentID:     "INC-pending-report",
		CorrelationID:  "corr-pending-report",
		Name:           "Pending report",
		Status:         model.WorkflowStatusPending,
		ImpactSnapshot: []byte(`{}`),
	}
	repo.seed(wf)

	if _, err := svc.GenerateResolutionReport(context.Background(), wf.ID); err != nil {
		t.Fatal(err)
	}
	if repo.reportsSaved != 0 {
		t.Fatalf("pending GET /report persisted %d report(s)", repo.reportsSaved)
	}
}

func TestListWorkflows_FiltersByStatus(t *testing.T) {
	svc, repo, _ := newTestService()

	repo.seed(&model.Workflow{ID: model.NewWorkflowID(), Status: model.WorkflowStatusRunning})
	repo.seed(&model.Workflow{ID: model.NewWorkflowID(), Status: model.WorkflowStatusCompleted})
	repo.seed(&model.Workflow{ID: model.NewWorkflowID(), Status: model.WorkflowStatusRunning})

	results, total, err := svc.ListWorkflows(context.Background(), repository.ListFilter{Status: "running"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2 || len(results) != 2 {
		t.Errorf("expected 2 running workflows, got total=%d len=%d", total, len(results))
	}
}

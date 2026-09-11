package services

import (
	"errors"
	"strings"
	"testing"
	"time"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

type recoveryRepositoryFake struct {
	created     *models.Recovery
	completed   *models.Recovery
	found       *models.Recovery
	createErr   error
	completeErr error
	getErr      error
	history     []*models.Recovery
}

func (f *recoveryRepositoryFake) Create(recovery *models.Recovery) error {
	f.created = recovery
	return f.createErr
}

func (f *recoveryRepositoryFake) Complete(recovery *models.Recovery) error {
	f.completed = recovery
	return f.completeErr
}

func (f *recoveryRepositoryFake) GetByID(string) (*models.Recovery, error) {
	return f.found, f.getErr
}

func (f *recoveryRepositoryFake) GetHistory() ([]*models.Recovery, error) {
	return f.history, nil
}

type recoveryEventPublisherFake struct {
	started   []*models.Recovery
	completed []*models.Recovery
	commands  []RecoveryPlan
}

type recoveryExecutorFake struct {
	plan  RecoveryPlan
	err   error
	calls int
}

func (f *recoveryExecutorFake) Execute(plan RecoveryPlan) error {
	f.plan = plan
	f.calls++
	return f.err
}

func (f *recoveryEventPublisherFake) PublishStarted(recovery *models.Recovery) error {
	f.started = append(f.started, recovery)
	return nil
}

func (f *recoveryEventPublisherFake) PublishCompleted(recovery *models.Recovery) error {
	f.completed = append(f.completed, recovery)
	return nil
}

func (f *recoveryEventPublisherFake) PublishRecoveryCommand(workflowID, incidentID, correlationID string) error {
	f.commands = append(f.commands, RecoveryPlan{
		WorkflowID:    workflowID,
		IncidentID:    incidentID,
		CorrelationID: correlationID,
	})
	return nil
}

func TestStartRecoveryCreatesRecoveringRecord(t *testing.T) {
	repository := &recoveryRepositoryFake{}
	service := NewRecoveryService(repository)

	recovery, err := service.StartRecovery("workflow-1", "incident-1")
	if err != nil {
		t.Fatalf("StartRecovery returned error: %v", err)
	}
	if repository.created != recovery {
		t.Fatal("StartRecovery did not pass the created recovery to the repository")
	}
	if !strings.HasPrefix(recovery.RecoveryID, "rec-") {
		t.Fatalf("RecoveryID = %q, want rec- prefix", recovery.RecoveryID)
	}
	if recovery.Status != "recovering" {
		t.Fatalf("Status = %q, want recovering", recovery.Status)
	}
	if recovery.StartedAt.IsZero() {
		t.Fatal("StartedAt is zero")
	}
}

func TestHandleWorkflowStartedCreatesCompletesAndPublishesRecovery(t *testing.T) {
	repository := &recoveryRepositoryFake{}
	publisher := &recoveryEventPublisherFake{}
	service := NewRecoveryService(repository, publisher)
	event := sharedevents.Event{
		EventType:     "WorkflowStarted",
		CorrelationID: "correlation-1",
		Payload: map[string]string{
			"workflow_id": "workflow-1",
			"incident_id": "incident-1",
		},
	}

	if err := service.HandleWorkflowStarted(event); err != nil {
		t.Fatalf("HandleWorkflowStarted returned error: %v", err)
	}
	if repository.created == nil || repository.created.WorkflowID != "workflow-1" {
		t.Fatalf("created recovery = %+v", repository.created)
	}
	if repository.created.CorrelationID != "correlation-1" {
		t.Fatalf("correlation ID = %q, want correlation-1", repository.created.CorrelationID)
	}
	if repository.completed != repository.created {
		t.Fatal("created recovery was not completed")
	}
	if len(publisher.started) != 1 || publisher.started[0] != repository.created {
		t.Fatal("RecoveryStarted was not published for the created recovery")
	}
	if len(publisher.completed) != 1 || publisher.completed[0] != repository.created {
		t.Fatal("RecoveryCompleted was not published for the completed recovery")
	}
}

func TestHandleWorkflowStartedExecutesPlan(t *testing.T) {
	repository := &recoveryRepositoryFake{}
	executor := &recoveryExecutorFake{}
	service := NewRecoveryServiceWithExecutor(repository, executor, nil)

	err := service.HandleWorkflowStarted(sharedevents.Event{
		EventType:     "WorkflowStarted",
		CorrelationID: "correlation-1",
		Payload: map[string]string{
			"workflow_id": "workflow-1",
			"incident_id": "incident-1",
		},
	})
	if err != nil {
		t.Fatalf("HandleWorkflowStarted returned error: %v", err)
	}
	if executor.calls != 1 {
		t.Fatalf("executor calls = %d, want 1", executor.calls)
	}
	if executor.plan.WorkflowID != "workflow-1" || executor.plan.IncidentID != "incident-1" || executor.plan.CorrelationID != "correlation-1" {
		t.Fatalf("executed plan = %+v", executor.plan)
	}
}

func TestHandleWorkflowStartedPersistsExecutionFailure(t *testing.T) {
	repository := &recoveryRepositoryFake{}
	executor := &recoveryExecutorFake{err: errors.New("execution failed")}
	publisher := &recoveryEventPublisherFake{}
	service := NewRecoveryServiceWithExecutor(repository, executor, publisher)

	err := service.HandleWorkflowStarted(sharedevents.Event{
		EventType: "WorkflowStarted",
		Payload: map[string]string{
			"workflow_id": "workflow-1",
			"incident_id": "incident-1",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "execution failed") {
		t.Fatalf("error = %v, want execution failure", err)
	}
	if repository.completed == nil || repository.completed.Status != "failed" {
		t.Fatalf("completed recovery = %+v", repository.completed)
	}
	if repository.completed.Error != "execution failed" || repository.completed.CompletedAt == nil {
		t.Fatalf("failed recovery = %+v", repository.completed)
	}
	if len(publisher.started) != 1 || len(publisher.completed) != 1 {
		t.Fatalf("published started=%d completed=%d, want one each", len(publisher.started), len(publisher.completed))
	}
	if publisher.completed[0].Status != "failed" {
		t.Fatalf("completion event status = %q, want failed", publisher.completed[0].Status)
	}
}

func TestExecuteRecoveryRejectsInvalidPlan(t *testing.T) {
	executor := &recoveryExecutorFake{}
	service := NewRecoveryServiceWithExecutor(&recoveryRepositoryFake{}, executor, nil)
	if err := service.ExecuteRecovery(RecoveryPlan{WorkflowID: "workflow-1"}); err == nil {
		t.Fatal("ExecuteRecovery accepted an invalid plan")
	}
	if executor.calls != 0 {
		t.Fatal("executor ran for an invalid plan")
	}
}

func TestGenerateRecoveryPlanUsesSupportedWorkflowData(t *testing.T) {
	service := NewRecoveryService(&recoveryRepositoryFake{})
	plan, err := service.GenerateRecoveryPlan(sharedevents.Event{
		EventType:     "WorkflowStarted",
		CorrelationID: "correlation-1",
		Payload: map[string]string{
			"workflow_id": "workflow-1",
			"incident_id": "incident-1",
		},
	})
	if err != nil {
		t.Fatalf("GenerateRecoveryPlan returned error: %v", err)
	}
	if plan.WorkflowID != "workflow-1" || plan.IncidentID != "incident-1" {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.CorrelationID != "correlation-1" {
		t.Fatalf("correlation ID = %q, want correlation-1", plan.CorrelationID)
	}
}

func TestHandleWorkflowStartedRejectsInvalidPayload(t *testing.T) {
	service := NewRecoveryService(&recoveryRepositoryFake{})
	for name, payload := range map[string]interface{}{
		"missing workflow":  map[string]string{"incident_id": "incident-1"},
		"missing incident":  map[string]string{"workflow_id": "workflow-1"},
		"malformed payload": "not an object",
	} {
		t.Run(name, func(t *testing.T) {
			err := service.HandleWorkflowStarted(sharedevents.Event{
				EventType: "WorkflowStarted",
				Payload:   payload,
			})
			if err == nil {
				t.Fatal("HandleWorkflowStarted returned nil error")
			}
		})
	}
}

func TestHandleWorkflowStartedIgnoresDuplicateWorkflow(t *testing.T) {
	existing := &models.Recovery{WorkflowID: "workflow-1", IncidentID: "incident-1"}
	repository := &recoveryRepositoryFake{history: []*models.Recovery{existing}}
	publisher := &recoveryEventPublisherFake{}
	service := NewRecoveryService(repository, publisher)
	event := sharedevents.Event{
		EventType: "WorkflowStarted",
		Payload: map[string]string{
			"workflow_id": "workflow-1",
			"incident_id": "incident-1",
		},
	}

	if err := service.HandleWorkflowStarted(event); err != nil {
		t.Fatalf("HandleWorkflowStarted returned error: %v", err)
	}
	if repository.created != nil {
		t.Fatal("duplicate event created another recovery")
	}
	if len(publisher.started) != 0 || len(publisher.completed) != 0 {
		t.Fatal("duplicate event published recovery events")
	}
}

func TestStartRecoveryValidatesRequiredIDs(t *testing.T) {
	service := NewRecoveryService(&recoveryRepositoryFake{})

	for name, identifiers := range map[string][2]string{
		"missing workflow": {"", "incident-1"},
		"missing incident": {"workflow-1", ""},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := service.StartRecovery(identifiers[0], identifiers[1]); err == nil {
				t.Fatal("StartRecovery returned nil error for invalid input")
			}
		})
	}
}

func TestStartRecoveryWrapsRepositoryError(t *testing.T) {
	repositoryErr := errors.New("insert failed")
	service := NewRecoveryService(&recoveryRepositoryFake{createErr: repositoryErr})

	_, err := service.StartRecovery("workflow-1", "incident-1")
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("error = %v, want wrapped repository error", err)
	}
	if !strings.Contains(err.Error(), "create recovery") {
		t.Fatalf("error = %q, want operation context", err)
	}
}

func TestCompleteRecoverySetsCompletionTime(t *testing.T) {
	repository := &recoveryRepositoryFake{}
	service := NewRecoveryService(repository)
	recovery := &models.Recovery{
		RecoveryID: "rec-1",
		Status:     "completed",
	}

	if err := service.CompleteRecovery(recovery); err != nil {
		t.Fatalf("CompleteRecovery returned error: %v", err)
	}
	if repository.completed != recovery {
		t.Fatal("CompleteRecovery did not pass the recovery to the repository")
	}
	if recovery.CompletedAt == nil || recovery.CompletedAt.After(time.Now().UTC()) {
		t.Fatal("CompleteRecovery did not set a valid completion time")
	}
}

func TestCompleteRecoveryPreservesNullableError(t *testing.T) {
	repository := &recoveryRepositoryFake{}
	service := NewRecoveryService(repository)
	recovery := &models.Recovery{
		RecoveryID: "rec-1",
		Status:     "failed",
		Error:      "action failed",
	}

	if err := service.CompleteRecovery(recovery); err != nil {
		t.Fatalf("CompleteRecovery returned error: %v", err)
	}
	if repository.completed.Error != "action failed" {
		t.Fatalf("Error = %q, want action failed", repository.completed.Error)
	}
}

func TestCompleteRecoveryRejectsNonTerminalStatus(t *testing.T) {
	service := NewRecoveryService(&recoveryRepositoryFake{})
	if err := service.CompleteRecovery(&models.Recovery{RecoveryID: "rec-1", Status: "recovering"}); err == nil {
		t.Fatal("CompleteRecovery accepted a non-terminal status")
	}
}

func TestGetRecoveryReturnsRecordWithEmptyNullableError(t *testing.T) {
	found := &models.Recovery{RecoveryID: "rec-1", Status: "recovering"}
	service := NewRecoveryService(&recoveryRepositoryFake{found: found})

	recovery, err := service.GetRecovery("rec-1")
	if err != nil {
		t.Fatalf("GetRecovery returned error: %v", err)
	}
	if recovery != found {
		t.Fatal("GetRecovery returned a different recovery")
	}
	if recovery.Error != "" {
		t.Fatalf("Error = %q, want empty nullable value", recovery.Error)
	}
}

func TestGetRecoveryWrapsRepositoryError(t *testing.T) {
	repositoryErr := errors.New("query failed")
	service := NewRecoveryService(&recoveryRepositoryFake{getErr: repositoryErr})

	_, err := service.GetRecovery("rec-1")
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("error = %v, want wrapped repository error", err)
	}
	if !strings.Contains(err.Error(), "get recovery") {
		t.Fatalf("error = %q, want operation context", err)
	}
}

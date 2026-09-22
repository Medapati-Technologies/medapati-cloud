package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

type fakeRepo struct {
	created   []*models.Recovery
	completed []*models.Recovery
	steps     map[int]*models.RecoveryStep
	duplicate bool
	createErr error
}

func (f *fakeRepo) Create(r *models.Recovery, steps []string) (bool, error) {
	if f.createErr != nil {
		return false, f.createErr
	}
	if f.duplicate {
		return false, nil
	}
	f.created = append(f.created, r)
	f.steps = map[int]*models.RecoveryStep{}
	for i, d := range steps {
		f.steps[i+1] = &models.RecoveryStep{
			RecoveryID:  r.RecoveryID,
			StepNumber:  i + 1,
			Description: d,
			Status:      models.StepStatusPending,
		}
	}
	return true, nil
}

func (f *fakeRepo) Complete(r *models.Recovery) error {
	f.completed = append(f.completed, r)
	return nil
}

func (f *fakeRepo) GetByID(string) (*models.Recovery, error) {
	if len(f.created) == 0 {
		return nil, sql.ErrNoRows
	}
	return f.created[0], nil
}

func (f *fakeRepo) GetHistory() ([]*models.Recovery, error) { return f.created, nil }

func (f *fakeRepo) UpdateStep(_ string, n int, status, statement string) error {
	step, ok := f.steps[n]
	if !ok {
		return sql.ErrNoRows
	}
	step.Status = status
	step.Statement = statement
	return nil
}

func (f *fakeRepo) GetSteps(string) ([]*models.RecoveryStep, error) {
	out := make([]*models.RecoveryStep, 0, len(f.steps))
	for i := 1; i <= len(f.steps); i++ {
		out = append(out, f.steps[i])
	}
	return out, nil
}

func (f *fakeRepo) GetLatestRecoveryID() (string, error) { return "", sql.ErrNoRows }

type fakePublisher struct {
	started        []*models.Recovery
	completed      []*models.Recovery
	completedSteps [][]*models.RecoveryStep
	onCompleted    func()
}

type fakeIncidentState struct {
	calls []string
	err   error
}

func (f *fakeIncidentState) UpdateState(_ context.Context, incidentID, state string) error {
	f.calls = append(f.calls, incidentID+":"+state)
	return f.err
}

func (f *fakePublisher) PublishStarted(r *models.Recovery) error {
	f.started = append(f.started, r)
	return nil
}

func (f *fakePublisher) PublishCompleted(r *models.Recovery, steps []*models.RecoveryStep) error {
	if f.onCompleted != nil {
		f.onCompleted()
	}
	f.completed = append(f.completed, r)
	f.completedSteps = append(f.completedSteps, steps)
	return nil
}

func TestRecoveryUpdatesIncidentBeforeCompletionEvent(t *testing.T) {
	repo := &fakeRepo{}
	state := &fakeIncidentState{}
	pub := &fakePublisher{onCompleted: func() {
		if len(state.calls) != 1 || state.calls[0] != "inc-1:RECOVERING" {
			t.Errorf("RECOVERING must precede RecoveryCompleted, calls=%v", state.calls)
		}
	}}
	service := NewRecoveryService(repo, pub, NewRecoveryExecutor(), state)
	if err := service.HandleWorkflowStarted(workflowStarted(t, "trace-1", "", validPayload())); err != nil {
		t.Fatal(err)
	}
	if len(pub.completed) != 1 {
		t.Fatalf("expected one completion event, got %d", len(pub.completed))
	}
}

func TestIncidentRejectionStopsSuccessfulCompletionEvent(t *testing.T) {
	state := &fakeIncidentState{err: errors.New("invalid transition")}
	pub := &fakePublisher{}
	service := NewRecoveryService(&fakeRepo{}, pub, NewRecoveryExecutor(), state)
	if err := service.HandleWorkflowStarted(workflowStarted(t, "trace-1", "", validPayload())); err == nil {
		t.Fatal("expected Incident rejection")
	}
	if len(pub.completed) != 0 {
		t.Fatal("published RecoveryCompleted before Incident accepted RECOVERING")
	}
}

// failingExecutor fails on the given step number.
type failingExecutor struct{ failOn int }

func (f failingExecutor) ExecuteStep(_ RecoveryPlan, n int, _ string) error {
	if n == f.failOn {
		return errors.New("boom")
	}
	return nil
}

func workflowStarted(t *testing.T, traceID, correlationID string, payload map[string]any) sharedevents.Event {
	t.Helper()

	event, err := sharedevents.New(
		sharedevents.EventTypeWorkflowStarted,
		"workflow-service",
		traceID,
		correlationID,
		payload,
	)
	if err != nil {
		t.Fatalf("build event: %v", err)
	}

	return event
}

func validPayload() map[string]any {
	return map[string]any{
		"workflowId": "wf-1",
		"incidentId": "inc-1",
		"action":     "restart_service",
		"target":     "payments",
	}
}

func payloadWithSteps(steps ...string) map[string]any {
	p := validPayload()
	p["steps"] = steps
	return p
}

func TestHandleWorkflowStarted_ConfirmsEveryStepInOrder(t *testing.T) {
	repo, pub := &fakeRepo{}, &fakePublisher{}
	service := NewRecoveryService(repo, pub, NewRecoveryExecutor(), &fakeIncidentState{})

	err := service.HandleWorkflowStarted(workflowStarted(t, "trace-1", "",
		payloadWithSteps("Stop payment service", "Clear cache", "Start payment service")))
	if err != nil {
		t.Fatalf("handle failed: %v", err)
	}

	if len(repo.steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(repo.steps))
	}

	for n := 1; n <= 3; n++ {
		step := repo.steps[n]
		if step.Status != models.StepStatusCompleted {
			t.Errorf("step %d not completed: %q", n, step.Status)
		}
		if !strings.Contains(step.Statement, "executed successfully") {
			t.Errorf("step %d has no confirmation statement: %q", n, step.Statement)
		}
	}

	if repo.steps[1].Description != "Stop payment service" {
		t.Errorf("step order not preserved: %q", repo.steps[1].Description)
	}

	if len(pub.started) != 1 || len(pub.completed) != 1 {
		t.Fatalf("expected one started and one completed event")
	}

	if pub.completed[0].Status != models.StatusCompleted {
		t.Errorf("expected completed, got %q", pub.completed[0].Status)
	}

	if len(pub.completedSteps[0]) != 3 {
		t.Errorf("RecoveryCompleted must carry the 3 step statements")
	}
}

func TestHandleWorkflowStarted_DefaultsToSpecSteps(t *testing.T) {
	repo, pub := &fakeRepo{}, &fakePublisher{}
	service := NewRecoveryService(repo, pub, NewRecoveryExecutor(), &fakeIncidentState{})

	if err := service.HandleWorkflowStarted(
		workflowStarted(t, "trace-1", "", validPayload()),
	); err != nil {
		t.Fatalf("handle failed: %v", err)
	}

	if len(repo.steps) != 3 {
		t.Fatalf("expected the 3 spec steps, got %d", len(repo.steps))
	}

	if repo.steps[2].Description != "Payment service recovered successfully" {
		t.Errorf("unexpected step 2: %q", repo.steps[2].Description)
	}

	for n := 1; n <= 3; n++ {
		if repo.steps[n].Status != models.StepStatusCompleted {
			t.Errorf("step %d not completed", n)
		}
	}
}

func TestHandleWorkflowStarted_StopsAtFailedStep(t *testing.T) {
	repo, pub := &fakeRepo{}, &fakePublisher{}
	service := NewRecoveryService(repo, pub, failingExecutor{failOn: 2}, &fakeIncidentState{})

	err := service.HandleWorkflowStarted(workflowStarted(t, "trace-1", "",
		payloadWithSteps("one", "two", "three")))
	if err == nil {
		t.Fatal("expected the step failure to surface")
	}

	if repo.steps[1].Status != models.StepStatusCompleted {
		t.Errorf("step 1 should be completed, got %q", repo.steps[1].Status)
	}
	if repo.steps[2].Status != models.StepStatusFailed {
		t.Errorf("step 2 should be failed, got %q", repo.steps[2].Status)
	}
	if repo.steps[3].Status != models.StepStatusPending {
		t.Errorf("step 3 should stay pending, got %q", repo.steps[3].Status)
	}

	if len(pub.completed) != 1 || pub.completed[0].Status != models.StatusFailed {
		t.Error("a failed recovery must still be published as failed")
	}
}

func TestHandleWorkflowStarted_PropagatesTraceIDUnchanged(t *testing.T) {
	repo, pub := &fakeRepo{}, &fakePublisher{}
	service := NewRecoveryService(repo, pub, NewRecoveryExecutor(), &fakeIncidentState{})

	const trace = "trace-must-survive"

	if err := service.HandleWorkflowStarted(
		workflowStarted(t, trace, "", validPayload()),
	); err != nil {
		t.Fatalf("handle failed: %v", err)
	}

	if got := pub.started[0].TraceID; got != trace {
		t.Errorf("TraceID changed: sent %q, published %q", trace, got)
	}

	if got := pub.started[0].CorrelationID; got != "" {
		t.Errorf("CorrelationID was invented: %q", got)
	}
}

func TestHandleWorkflowStarted_DuplicateIsDropped(t *testing.T) {
	repo, pub := &fakeRepo{duplicate: true}, &fakePublisher{}
	service := NewRecoveryService(repo, pub, NewRecoveryExecutor(), &fakeIncidentState{})

	if err := service.HandleWorkflowStarted(
		workflowStarted(t, "trace-1", "", validPayload()),
	); err != nil {
		t.Fatalf("a duplicate must be dropped quietly: %v", err)
	}

	if len(pub.started) != 0 {
		t.Error("a duplicate event must not publish anything")
	}
}

func TestStartRecovery_RequiresTraceID(t *testing.T) {
	service := NewRecoveryService(&fakeRepo{}, &fakePublisher{}, NewRecoveryExecutor(), &fakeIncidentState{})

	_, err := service.StartRecovery(RecoveryPlan{WorkflowID: "wf-1", IncidentID: "inc-1"})

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCompleteRecovery_RejectsNonTerminalStatus(t *testing.T) {
	service := NewRecoveryService(&fakeRepo{}, &fakePublisher{}, NewRecoveryExecutor(), &fakeIncidentState{})

	err := service.CompleteRecovery(&models.Recovery{
		RecoveryID: "rec-1",
		Status:     models.StatusRecovering,
	})

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestGetStatements_ReturnsConfirmationDocument(t *testing.T) {
	repo, pub := &fakeRepo{}, &fakePublisher{}
	service := NewRecoveryService(repo, pub, NewRecoveryExecutor(), &fakeIncidentState{})

	if err := service.HandleWorkflowStarted(
		workflowStarted(t, "trace-1", "", payloadWithSteps("one", "two")),
	); err != nil {
		t.Fatalf("handle failed: %v", err)
	}

	document, err := service.GetStatements(repo.created[0].RecoveryID)
	if err != nil {
		t.Fatalf("GetStatements failed: %v", err)
	}

	if len(document.Statements) != 2 || document.Status != models.StatusCompleted {
		t.Errorf("unexpected statements document: %+v", document)
	}
}

package services

import (
	"errors"
	"testing"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

type fakeRepo struct {
	created   []*models.Recovery
	completed []*models.Recovery
	duplicate bool
	createErr error
}

func (f *fakeRepo) Create(r *models.Recovery) (bool, error) {
	if f.createErr != nil {
		return false, f.createErr
	}

	if f.duplicate {
		return false, nil
	}

	f.created = append(f.created, r)

	return true, nil
}

func (f *fakeRepo) Complete(r *models.Recovery) error {
	f.completed = append(f.completed, r)

	return nil
}

func (f *fakeRepo) GetByID(string) (*models.Recovery, error) {
	return nil, nil
}

func (f *fakeRepo) GetHistory() ([]*models.Recovery, error) {
	return f.created, nil
}

type fakePublisher struct {
	started   []*models.Recovery
	completed []*models.Recovery
}

func (f *fakePublisher) PublishStarted(
	r *models.Recovery,
) error {
	f.started = append(f.started, r)

	return nil
}

func (f *fakePublisher) PublishCompleted(
	r *models.Recovery,
) error {
	f.completed = append(f.completed, r)

	return nil
}

func workflowStarted(
	t *testing.T,
	traceID string,
	correlationID string,
	payload map[string]string,
) sharedevents.Event {

	t.Helper()

	event, err := sharedevents.New(
		sharedevents.EventTypeWorkflowStarted,
		"workflow-service",
		traceID,
		correlationID,
		payload,
	)

	if err != nil {
		t.Fatalf(
			"build event: %v",
			err,
		)
	}

	return event
}

// Workflow -> Recovery payload.
//
// These are the four fields Recovery receives from Workflow.
func validPayload() map[string]string {
	return map[string]string{
		"workflowId": "wf-1",
		"incidentId": "inc-1",
		"action":     "restart_service",
		"target":     "payments",
	}
}

func TestHandleWorkflowStarted_PublishesStartedAndCompleted(
	t *testing.T,
) {
	repo, pub := &fakeRepo{}, &fakePublisher{}

	service := NewRecoveryService(
		repo,
		pub,
		nil,
	)

	if err := service.HandleWorkflowStarted(
		workflowStarted(
			t,
			"trace-abc",
			"",
			validPayload(),
		),
	); err != nil {
		t.Fatalf(
			"handle failed: %v",
			err,
		)
	}

	if len(pub.started) != 1 ||
		len(pub.completed) != 1 {

		t.Fatalf(
			"expected one started and one completed, got %d and %d",
			len(pub.started),
			len(pub.completed),
		)
	}

	if pub.completed[0].Status != models.StatusCompleted {
		t.Errorf(
			"expected completed status, got %q",
			pub.completed[0].Status,
		)
	}
}

func TestHandleWorkflowStarted_CarriesActionAndTarget(
	t *testing.T,
) {
	repo, pub := &fakeRepo{}, &fakePublisher{}

	service := NewRecoveryService(
		repo,
		pub,
		nil,
	)

	if err := service.HandleWorkflowStarted(
		workflowStarted(
			t,
			"trace-1",
			"",
			validPayload(),
		),
	); err != nil {
		t.Fatalf(
			"handle failed: %v",
			err,
		)
	}

	if len(pub.completed) != 1 {
		t.Fatalf(
			"expected one completed recovery, got %d",
			len(pub.completed),
		)
	}

	recovery := pub.completed[0]

	if recovery.Action != "restart_service" {
		t.Errorf(
			"expected action restart_service, got %q",
			recovery.Action,
		)
	}

	if recovery.Target != "payments" {
		t.Errorf(
			"expected target payments, got %q",
			recovery.Target,
		)
	}
}

func TestHandleWorkflowStarted_PropagatesTraceIDUnchanged(
	t *testing.T,
) {
	repo, pub := &fakeRepo{}, &fakePublisher{}

	service := NewRecoveryService(
		repo,
		pub,
		nil,
	)

	const trace = "trace-must-survive"

	if err := service.HandleWorkflowStarted(
		workflowStarted(
			t,
			trace,
			"",
			validPayload(),
		),
	); err != nil {
		t.Fatalf(
			"handle failed: %v",
			err,
		)
	}

	if got := pub.started[0].TraceID; got != trace {
		t.Errorf(
			"TraceID changed: sent %q, published %q",
			trace,
			got,
		)
	}
}

func TestHandleWorkflowStarted_DoesNotFabricateCorrelationID(
	t *testing.T,
) {
	repo, pub := &fakeRepo{}, &fakePublisher{}

	service := NewRecoveryService(
		repo,
		pub,
		nil,
	)

	if err := service.HandleWorkflowStarted(
		workflowStarted(
			t,
			"trace-1",
			"",
			validPayload(),
		),
	); err != nil {
		t.Fatalf(
			"handle failed: %v",
			err,
		)
	}

	if got := pub.started[0].CorrelationID; got != "" {
		t.Errorf(
			"CorrelationID was invented: %q",
			got,
		)
	}
}

func TestHandleWorkflowStarted_DuplicateIsDropped(
	t *testing.T,
) {
	repo, pub := &fakeRepo{
		duplicate: true,
	}, &fakePublisher{}

	service := NewRecoveryService(
		repo,
		pub,
		nil,
	)

	if err := service.HandleWorkflowStarted(
		workflowStarted(
			t,
			"trace-1",
			"",
			validPayload(),
		),
	); err != nil {
		t.Fatalf(
			"a duplicate must be dropped quietly: %v",
			err,
		)
	}

	if len(pub.started) != 0 {
		t.Error(
			"a duplicate event must not publish anything",
		)
	}
}

func TestStartRecovery_RequiresTraceID(
	t *testing.T,
) {
	service := NewRecoveryService(
		&fakeRepo{},
		&fakePublisher{},
		nil,
	)

	_, err := service.StartRecovery(
		RecoveryPlan{
			WorkflowID: "wf-1",
			IncidentID: "inc-1",
		},
	)

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf(
			"a recovery without a TraceID must be rejected, got %v",
			err,
		)
	}
}

func TestCompleteRecovery_RejectsNonTerminalStatus(
	t *testing.T,
) {
	service := NewRecoveryService(
		&fakeRepo{},
		&fakePublisher{},
		nil,
	)

	err := service.CompleteRecovery(
		&models.Recovery{
			RecoveryID: "rec-1",
			Status:     models.StatusRecovering,
		},
	)

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf(
			"expected ErrInvalidInput, got %v",
			err,
		)
	}
}

func TestHandleWorkflowStarted_ExecutorFailureMarksRecoveryFailed(
	t *testing.T,
) {
	repo, pub := &fakeRepo{}, &fakePublisher{}

	service := NewRecoveryService(
		repo,
		pub,
		failingExecutor{},
	)

	if err := service.HandleWorkflowStarted(
		workflowStarted(
			t,
			"trace-1",
			"",
			validPayload(),
		),
	); err == nil {
		t.Fatal(
			"expected the executor failure to surface",
		)
	}

	if len(pub.completed) != 1 ||
		pub.completed[0].Status != models.StatusFailed {

		t.Error(
			"a failed execution must still be published as failed",
		)
	}
}

type failingExecutor struct{}

func (failingExecutor) Execute(
	RecoveryPlan,
) error {
	return errors.New("boom")
}
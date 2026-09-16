package services

import (
	"errors"
	"log"
	"testing"
)

type recoveryCommandPublisherFake struct {
	workflowID    string
	incidentID    string
	correlationID string
	err           error
	calls         int
}

func (f *recoveryCommandPublisherFake) PublishRecoveryCommand(workflowID, incidentID, correlationID string) error {
	f.workflowID = workflowID
	f.incidentID = incidentID
	f.correlationID = correlationID
	f.calls++
	return f.err
}

func TestRecoveryExecutorPublishesRetryCommand(t *testing.T) {
	publisher := &recoveryCommandPublisherFake{}
	executor := NewRecoveryExecutor(publisher, log.New(testWriter{t}, "", 0))
	plan := RecoveryPlan{
		WorkflowID:    "workflow-1",
		IncidentID:    "incident-1",
		CorrelationID: "correlation-1",
	}

	if err := executor.Execute(plan); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if publisher.calls != 1 {
		t.Fatalf("publisher calls = %d, want 1", publisher.calls)
	}
	if publisher.workflowID != plan.WorkflowID || publisher.incidentID != plan.IncidentID || publisher.correlationID != plan.CorrelationID {
		t.Fatalf("published command = %q/%q/%q, want %+v", publisher.workflowID, publisher.incidentID, publisher.correlationID, plan)
	}
}

func TestRecoveryExecutorReturnsPublisherError(t *testing.T) {
	publisherErr := errors.New("NATS publish failed")
	publisher := &recoveryCommandPublisherFake{err: publisherErr}
	executor := NewRecoveryExecutor(publisher, log.New(testWriter{t}, "", 0))

	err := executor.Execute(RecoveryPlan{WorkflowID: "workflow-1", IncidentID: "incident-1"})
	if !errors.Is(err, publisherErr) {
		t.Fatalf("error = %v, want wrapped publisher error", err)
	}
	if publisher.calls != 1 {
		t.Fatalf("publisher calls = %d, want 1", publisher.calls)
	}
}

func TestRecoveryExecutorRejectsInvalidPlanWithoutPublishing(t *testing.T) {
	publisher := &recoveryCommandPublisherFake{}
	executor := NewRecoveryExecutor(publisher, log.New(testWriter{t}, "", 0))

	for name, plan := range map[string]RecoveryPlan{
		"missing workflow":    {IncidentID: "incident-1"},
		"missing incident":    {WorkflowID: "workflow-1"},
		"whitespace workflow": {WorkflowID: "  ", IncidentID: "incident-1"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := executor.Execute(plan); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("error = %v, want invalid input", err)
			}
		})
	}
	if publisher.calls != 0 {
		t.Fatalf("publisher calls = %d, want 0", publisher.calls)
	}
}

func TestRecoveryExecutorRequiresPublisher(t *testing.T) {
	executor := NewRecoveryExecutor(nil, log.New(testWriter{t}, "", 0))

	err := executor.Execute(RecoveryPlan{WorkflowID: "workflow-1", IncidentID: "incident-1"})
	if !errors.Is(err, ErrRecoveryCommandPublisherRequired) {
		t.Fatalf("error = %v, want missing publisher error", err)
	}
}

type testWriter struct {
	t *testing.T
}

func (w testWriter) Write(data []byte) (int, error) {
	w.t.Log(string(data))
	return len(data), nil
}

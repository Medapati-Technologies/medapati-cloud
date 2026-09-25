//go:build integration

package validator

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/incident"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
)

func TestIntegration_IncidentStateBeforeCompletionEvent(t *testing.T) {
	const trace = "trace-incident-state-order"
	patched := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v1/incidents/inc-int-order/state" {
			t.Errorf("unexpected Incident request: %s %s", r.Method, r.URL.Path)
		}
		var body struct {
			NewState string `json:"newState"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewState != incident.StateValidated {
			t.Errorf("unexpected Incident state request: %+v, %v", body, err)
		}
		close(patched)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	watcher := listen(t, connect(t), trace)
	m := NewManager(storage.NewMemoryStore(), connect(t), incident.NewClient(server.URL))
	payload := samplePayload()
	payload.IncidentID = "inc-int-order"
	payload.TraceID = trace
	if _, err := m.RunValidation(payload, trace, ""); err != nil {
		t.Fatal(err)
	}
	event := awaitEvent(t, watcher)
	select {
	case <-patched:
	default:
		t.Fatalf("ValidationCompleted arrived before Incident accepted VALIDATED: %+v", event)
	}
}

func TestIntegration_IncidentRejectionPreventsCompletionEvent(t *testing.T) {
	const trace = "trace-incident-state-rejected"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "invalid transition", http.StatusBadRequest)
	}))
	defer server.Close()

	watcher := listen(t, connect(t), trace)
	m := NewManager(storage.NewMemoryStore(), connect(t), incident.NewClient(server.URL))
	payload := samplePayload()
	payload.TraceID = trace
	if _, err := m.RunValidation(payload, trace, ""); err == nil || !strings.Contains(err.Error(), "HTTP 400") {
		t.Fatalf("expected Incident rejection, got %v", err)
	}
	select {
	case event := <-watcher:
		t.Fatalf("published after Incident rejected state change: %+v", event)
	case <-time.After(300 * time.Millisecond):
	}
}

const eventWait = 5 * time.Second

func TestIntegration_ClosedNATSRejectsSubscribeAndPublish(t *testing.T) {
	nc := connect(t)
	if err := nc.Close(); err != nil {
		t.Fatal(err)
	}
	m := NewManager(storage.NewMemoryStore(), nc, &fakeIncidentState{})
	if err := m.Subscribe(); err == nil {
		t.Fatal("closed NATS connection accepted a subscription")
	}
	v, err := m.RunValidation(samplePayload(), "trace-closed-nats", "")
	if err == nil || !strings.Contains(err.Error(), "publish ValidationCompleted") {
		t.Fatalf("expected publish failure, got %v", err)
	}
	if v == nil {
		t.Fatal("stored validation was not returned with the publish error")
	}
	if _, found := m.GetValidation(v.TraceID); !found {
		t.Fatal("publish failure lost the stored validation")
	}
}

func natsURL() string {
	if u := os.Getenv("NATS_URL"); u != "" {
		return u
	}
	return "nats://localhost:4222"
}

func connect(t *testing.T) *sharednats.Client {
	t.Helper()
	c, err := sharednats.Connect(natsURL())
	if err != nil {
		t.Fatalf("NATS unreachable at %s: %v\nStart it with: docker compose up -d nats", natsURL(), err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func listen(t *testing.T, c *sharednats.Client, traceID string) <-chan sharedevents.Event {
	t.Helper()
	got := make(chan sharedevents.Event, 4)
	if err := c.Subscribe(sharedevents.SubjectValidationCompleted, func(e sharedevents.Event) {
		if e.TraceID == traceID {
			got <- e
		}
	}); err != nil {
		t.Fatalf("could not subscribe to %s: %v", sharedevents.SubjectValidationCompleted, err)
	}
	return got
}

func publishRecoveryCompleted(t *testing.T, c *sharednats.Client, traceID, correlationID string, p models.RecoveryPayload) {
	t.Helper()
	p.TraceID = traceID
	if p.Status == "" {
		p.Status = "completed"
	}
	evt, err := sharedevents.New(
		sharedevents.EventTypeRecoveryCompleted,
		"recovery-service",
		traceID,
		correlationID,
		p,
	)
	if err != nil {
		t.Fatalf("could not build event: %v", err)
	}
	if err := c.Publish(sharedevents.SubjectRecoveryCompleted, evt); err != nil {
		t.Fatalf("could not publish: %v", err)
	}
}

func awaitEvent(t *testing.T, ch <-chan sharedevents.Event) sharedevents.Event {
	t.Helper()
	select {
	case e := <-ch:
		return e
	case <-time.After(eventWait):
		t.Fatal("no ValidationCompleted published within " + eventWait.String())
		return sharedevents.Event{}
	}
}

func decodePayload(t *testing.T, e sharedevents.Event) models.ValidationPayload {
	t.Helper()
	var p models.ValidationPayload
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		t.Fatalf("published payload did not decode: %v -- raw: %s", err, string(e.Payload))
	}
	return p
}

// startManager wires a Manager onto a live NATS connection.
func startManager(t *testing.T, traceID string) (*Manager, <-chan sharedevents.Event) {
	t.Helper()

	watcher := listen(t, connect(t), traceID)

	m := NewManager(storage.NewMemoryStore(), connect(t), &fakeIncidentState{})
	if err := m.Subscribe(); err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	// Give the subscription a moment to register.
	time.Sleep(200 * time.Millisecond)

	return m, watcher
}

// A completed recovery report produces a passed validation, published downstream.
func TestIntegration_RecoveryCompleted_ReportedSuccessPasses(t *testing.T) {
	const trace = "trace-integration-pass"
	const correlation = "corr-integration-pass"
	_, watcher := startManager(t, trace)

	input := models.RecoveryPayload{
		RecoveryID:  "rec-int-1",
		IncidentID:  "inc-int-1",
		Target:      "payments",
		TraceID:     trace,
		Status:      "completed",
		InitiatedBy: "integration-test",
	}
	publishRecoveryCompleted(t, connect(t), trace, correlation, input)

	evt := awaitEvent(t, watcher)
	p := decodePayload(t, evt)

	if evt.EventType != sharedevents.EventTypeValidationCompleted {
		t.Errorf("wrong event type: %s", evt.EventType)
	}
	if evt.Source != models.ValidationSource {
		t.Errorf("wrong source: %s", evt.Source)
	}
	if evt.TraceID != trace || evt.CorrelationID != correlation {
		t.Errorf("trace/correlation IDs changed: trace=%q correlation=%q", evt.TraceID, evt.CorrelationID)
	}
	if p.ValidationStatus != string(models.StatusPassed) {
		t.Errorf("expected success, got %s (%s)", p.ValidationStatus, p.Message)
	}
	if p.RecoveryID != "rec-int-1" {
		t.Errorf("recoveryId not carried through: %q", p.RecoveryID)
	}
	if err := sharedevents.Validate(evt); err != nil {
		t.Errorf("published event does not follow the shared envelope: %v", err)
	}
	if p.Message != "payments passed validation - 4 of 4 checks passed" || len(p.Checks) != 4 {
		t.Errorf("event is missing the complete validation result: %+v", p)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(evt.Payload, &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != 6 {
		t.Errorf("ValidationCompleted payload has unexpected fields: %s", evt.Payload)
	}
	for _, name := range []string{"recoveryId", "incidentId", "serviceName", "validationStatus", "checks", "message"} {
		if _, ok := fields[name]; !ok {
			t.Errorf("ValidationCompleted payload is missing %s: %s", name, evt.Payload)
		}
	}
}

// A failed recovery report must arrive downstream as failed.
func TestIntegration_RecoveryCompleted_ReportedFailureFails(t *testing.T) {
	const trace = "trace-integration-fail"
	_, watcher := startManager(t, trace)

	input := models.RecoveryPayload{
		RecoveryID: "rec-int-2",
		IncidentID: "inc-int-2",
		Target:     "payments",
		TraceID:    trace,
		Status:     "failed",
		Error:      "executor unavailable",
	}
	publishRecoveryCompleted(t, connect(t), trace, "", input)

	p := decodePayload(t, awaitEvent(t, watcher))

	if p.ValidationStatus != string(models.StatusFailed) {
		t.Fatalf("a failed recovery published %q downstream", p.ValidationStatus)
	}
	if p.Message == "" {
		t.Error("failure reason did not survive the event round trip")
	}
}

// TraceID must arrive on the published event exactly as it was received.
func TestIntegration_TraceIDIsPropagatedUnchanged(t *testing.T) {
	const trace = "trace-must-survive-unchanged"
	_, watcher := startManager(t, trace)
	publishRecoveryCompleted(t, connect(t), trace, "", models.RecoveryPayload{
		RecoveryID: "rec-int-3",
		Target:     "payments",
	})

	evt := awaitEvent(t, watcher)
	if evt.TraceID != trace {
		t.Fatalf("TraceID changed in transit: sent %q, published %q", trace, evt.TraceID)
	}
}

// CorrelationID must never be invented when it is empty upstream.
func TestIntegration_CorrelationIDIsNotFabricated(t *testing.T) {
	_, watcher := startManager(t, "trace-corr-check")

	publishRecoveryCompleted(t, connect(t), "trace-corr-check", "", models.RecoveryPayload{
		RecoveryID: "rec-int-4",
		Target:     "payments",
	})

	if evt := awaitEvent(t, watcher); evt.CorrelationID != "" {
		t.Errorf("CorrelationID was invented: %q -- only correlation-service may mint one", evt.CorrelationID)
	}
}

// RecoveryStarted must not trigger a validation.
func TestIntegration_RecoveryStartedIsIgnored(t *testing.T) {
	m, watcher := startManager(t, "trace-started-only")

	evt, err := sharedevents.New(
		sharedevents.EventTypeRecoveryStarted,
		"recovery-service",
		"trace-started-only",
		"",
		models.RecoveryPayload{RecoveryID: "rec-int-5", Target: "payments"},
	)
	if err != nil {
		t.Fatalf("build event: %v", err)
	}
	if err := connect(t).Publish(sharedevents.SubjectRecoveryCompleted, evt); err != nil {
		t.Fatalf("publish: %v", err)
	}

	select {
	case got := <-watcher:
		t.Fatalf("RecoveryStarted triggered a validation: %s", string(got.Payload))
	case <-time.After(2 * time.Second):
		// correct: nothing published
	}
	if result, found := m.GetByRecoveryID("rec-int-5"); found {
		t.Fatalf("RecoveryStarted created a validation result: %+v", result)
	}
}

// A malformed payload must be dropped with a log, not crash the subscriber.
func TestIntegration_MalformedPayloadDoesNotPublish(t *testing.T) {
	_, watcher := startManager(t, "trace-malformed")

	evt, err := sharedevents.New(
		sharedevents.EventTypeRecoveryCompleted,
		"recovery-service",
		"trace-malformed",
		"",
		"this is a string, not a recovery payload",
	)
	if err != nil {
		t.Fatalf("build event: %v", err)
	}
	if err := connect(t).Publish(sharedevents.SubjectRecoveryCompleted, evt); err != nil {
		t.Fatalf("publish: %v", err)
	}

	select {
	case got := <-watcher:
		t.Fatalf("a malformed recovery event produced a validation: %s", string(got.Payload))
	case <-time.After(2 * time.Second):
		// correct
	}
}

// A completion with no incident ID must fail the payload check.
func TestIntegration_IncompletePayloadFailsDownstream(t *testing.T) {

	watcher := listen(t, connect(t), "trace-unknown-svc")
	m := NewManager(storage.NewMemoryStore(), connect(t), &fakeIncidentState{})
	if err := m.Subscribe(); err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	time.Sleep(200 * time.Millisecond)

	publishRecoveryCompleted(t, connect(t), "trace-unknown-svc", "", models.RecoveryPayload{
		RecoveryID: "rec-int-6",
		Target:     "payments",
	})

	if p := decodePayload(t, awaitEvent(t, watcher)); p.ValidationStatus != string(models.StatusFailed) {
		t.Errorf("incomplete payload should fail, got %s", p.ValidationStatus)
	}
}

package simulator

import (
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Medapati-Technologies/medapati-cloud/internal/models"
	"github.com/Medapati-Technologies/medapati-cloud/internal/storage"
)

// fakePublisher records every Publish call so tests can assert on what
// would have gone out over NATS, without needing a real broker.
type fakePublisher struct {
	mu   sync.Mutex
	msgs []publishedMsg
}

type publishedMsg struct {
	subject string
	data    []byte
}

func (f *fakePublisher) Publish(subject string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.msgs = append(f.msgs, publishedMsg{subject: subject, data: data})
	return nil
}

func (f *fakePublisher) all() []publishedMsg {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]publishedMsg, len(f.msgs))
	copy(out, f.msgs)
	return out
}

func newTestManager() (*Manager, *fakePublisher, storage.Store) {
	store := storage.NewMemoryStore()
	pub := &fakePublisher{}
	return NewManager(store, pub), pub, store
}

func TestStartSimulation_HappyPath(t *testing.T) {
	m, pub, _ := newTestManager()

	sim, err := m.StartSimulation("high-cpu", StartOptions{}, "test-user", "req-1", "trace-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sim.State != models.StateRunning {
		t.Errorf("expected state RUNNING, got %s", sim.State)
	}
	if sim.SimulationID == "" || sim.SimulationID[:4] != models.SimulationIDPrefix {
		t.Errorf("expected SimulationID to have prefix %q, got %q", models.SimulationIDPrefix, sim.SimulationID)
	}
	if sim.CorrelationID != "" {
		t.Errorf("expected CorrelationID to be empty (only correlation-service generates one), got %q", sim.CorrelationID)
	}
	if sim.TraceID != "trace-1" {
		t.Errorf("expected caller TraceID to be preserved, got %q", sim.TraceID)
	}

	msgs := pub.all()
	if len(msgs) != 1 {
		t.Fatalf("expected exactly 1 published message, got %d", len(msgs))
	}

	msg := msgs[0]
	if msg.subject != models.SubjectTelemetryEvents {
		t.Fatalf("expected subject %q, got %q", models.SubjectTelemetryEvents, msg.subject)
	}

	var evt struct {
		EventID       string        `json:"eventId"`
		EventType     string        `json:"eventType"`
		Source        string        `json:"source"`
		TraceID       string        `json:"traceId"`
		CorrelationID string        `json:"correlationId"`
		Payload       models.Health `json:"payload"`
	}
	if err := json.Unmarshal(msg.data, &evt); err != nil {
		t.Fatalf("failed to unmarshal telemetry event: %v", err)
	}
	if evt.EventID == "" {
		t.Error("expected generated EventID")
	}
	if evt.EventType != models.EventTypeTelemetryReceived {
		t.Errorf("expected EventType %q, got %q", models.EventTypeTelemetryReceived, evt.EventType)
	}
	if evt.Source != models.SourceSimulationService {
		t.Errorf("expected Source %q, got %q", models.SourceSimulationService, evt.Source)
	}
	if evt.CorrelationID != "" {
		t.Errorf("expected event CorrelationID to be empty, got %q", evt.CorrelationID)
	}
	if evt.TraceID != sim.TraceID || evt.TraceID == "" {
		t.Errorf("expected non-empty envelope TraceID matching simulation, got %q vs %q", evt.TraceID, sim.TraceID)
	}
	if evt.Payload.Status != "" || evt.Payload.Version != "" {
		t.Errorf("expected blank status/version, got status=%q version=%q", evt.Payload.Status, evt.Payload.Version)
	}
	if evt.Payload.Service != sim.ScenarioName {
		t.Errorf("expected service %q, got %q", sim.ScenarioName, evt.Payload.Service)
	}
}

func TestStartSimulation_GeneratesTraceIDWhenMissing(t *testing.T) {
	m, pub, _ := newTestManager()

	sim, err := m.StartSimulation("high-cpu", StartOptions{}, "test-user", "req-generated-trace", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sim.TraceID == "" {
		t.Fatal("expected Simulation Service to generate a TraceID")
	}

	msgs := pub.all()
	if len(msgs) != 1 {
		t.Fatalf("expected exactly 1 published message, got %d", len(msgs))
	}
	var evt struct {
		TraceID string `json:"traceId"`
	}
	if err := json.Unmarshal(msgs[0].data, &evt); err != nil {
		t.Fatalf("failed to unmarshal event: %v", err)
	}
	if evt.TraceID != sim.TraceID {
		t.Fatalf("expected published TraceID %q, got %q", sim.TraceID, evt.TraceID)
	}
}

func TestStartSimulation_UnknownScenario(t *testing.T) {
	m, _, _ := newTestManager()

	_, err := m.StartSimulation("not-a-real-scenario", StartOptions{}, "test-user", "req-2", "trace-2")
	if err != ErrScenarioNotFound {
		t.Fatalf("expected ErrScenarioNotFound, got %v", err)
	}
}

func TestStartSimulation_DisallowedParam(t *testing.T) {
	m, _, _ := newTestManager()

	_, err := m.StartSimulation("high-cpu", StartOptions{
		Params: map[string]interface{}{"totallyBogus": 1},
	}, "test-user", "req-3", "trace-3")

	if !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam, got %v", err)
	}
}

func TestStartSimulation_InvalidSchedule(t *testing.T) {
	m, _, _ := newTestManager()

	past := time.Now().Add(-time.Hour)
	_, err := m.StartSimulation("high-cpu", StartOptions{ScheduledFor: &past}, "test-user", "req-4", "trace-4")

	if err != ErrInvalidSchedule {
		t.Fatalf("expected ErrInvalidSchedule, got %v", err)
	}
}

func TestGetAndListSimulations(t *testing.T) {
	m, _, _ := newTestManager()

	sim, err := m.StartSimulation("high-cpu", StartOptions{}, "test-user", "req-5", "trace-5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, exists := m.GetSimulation(sim.SimulationID)
	if !exists {
		t.Fatal("expected to find the simulation we just started")
	}
	if got.SimulationID != sim.SimulationID {
		t.Errorf("expected matching SimulationID, got %q vs %q", got.SimulationID, sim.SimulationID)
	}

	all := m.ListSimulations()
	if len(all) != 1 {
		t.Errorf("expected 1 simulation in the list, got %d", len(all))
	}
}

func TestCancelSimulation(t *testing.T) {
	m, _, _ := newTestManager()

	sim, err := m.StartSimulation("high-cpu", StartOptions{}, "test-user", "req-6", "trace-6")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ok := m.CancelSimulation(sim.SimulationID); !ok {
		t.Fatal("expected CancelSimulation to succeed")
	}

	got, _ := m.GetSimulation(sim.SimulationID)
	if got.State != models.StateCancelled {
		t.Errorf("expected state CANCELLED, got %s", got.State)
	}

	if ok := m.CancelSimulation("sim-does-not-exist"); ok {
		t.Error("expected CancelSimulation to fail for an unknown ID")
	}
}

func TestStartSimulation_ProfileAndPlanIDsPassThrough(t *testing.T) {
	m, _, _ := newTestManager()

	sim, err := m.StartSimulation("high-cpu", StartOptions{
		ProfileID: "prof-abc",
		PlanID:    "plan-xyz",
	}, "test-user", "req-7", "trace-7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sim.ProfileID != "prof-abc" || sim.PlanID != "plan-xyz" {
		t.Errorf("expected ProfileID/PlanID to pass through, got %q/%q", sim.ProfileID, sim.PlanID)
	}
}

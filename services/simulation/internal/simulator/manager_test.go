package simulator

import (
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/storage"
)

// fakePublisher records every Publish call so tests can assert on what
// would have gone out over NATS, without needing a real broker.
type fakePublisher struct {
	mu   sync.Mutex
	msgs []publishedMsg
}

type publishedMsg struct {
	subject string
	event   events.Event
}

func (f *fakePublisher) Publish(subject string, event events.Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.msgs = append(f.msgs, publishedMsg{
		subject: subject,
		event:   event,
	})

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

	sim, err := m.StartSimulation(
		"high-cpu",
		StartOptions{},
		"test-user",
		"req-1",
		"trace-1",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sim.State != models.StateRunning {
		t.Errorf("expected state RUNNING, got %s", sim.State)
	}

	if sim.SimulationID == "" || sim.SimulationID[:4] != models.SimulationIDPrefix {
		t.Errorf(
			"expected SimulationID to have prefix %q, got %q",
			models.SimulationIDPrefix,
			sim.SimulationID,
		)
	}

	if sim.CorrelationID != "" {
		t.Errorf(
			"expected CorrelationID to be empty (only correlation-service generates one), got %q",
			sim.CorrelationID,
		)
	}

	if sim.TraceID != "trace-1" {
		t.Errorf(
			"expected caller TraceID to be preserved, got %q",
			sim.TraceID,
		)
	}

	msgs := pub.all()
	if len(msgs) != 1 {
		t.Fatalf("expected exactly 1 published message, got %d", len(msgs))
	}

	msg := msgs[0]

	// Simulation publishes FailureSimulated on failure.simulated.
	if msg.subject != events.SubjectFailureSimulated {
		t.Fatalf(
			"expected subject %q, got %q",
			events.SubjectFailureSimulated,
			msg.subject,
		)
	}

	// Verify the shared event envelope.
	evt := msg.event

	if evt.EventID == "" {
		t.Error("expected generated EventID")
	}

	if evt.EventType != events.EventTypeFailureSimulated {
		t.Errorf(
			"expected EventType %q, got %q",
			events.EventTypeFailureSimulated,
			evt.EventType,
		)
	}

	if evt.Source != events.SourceSimulationService {
		t.Errorf(
			"expected Source %q, got %q",
			events.SourceSimulationService,
			evt.Source,
		)
	}

	if evt.CorrelationID != "" {
		t.Errorf(
			"expected event CorrelationID to be empty, got %q",
			evt.CorrelationID,
		)
	}

	if evt.TraceID != sim.TraceID || evt.TraceID == "" {
		t.Errorf(
			"expected non-empty envelope TraceID matching simulation, got %q vs %q",
			evt.TraceID,
			sim.TraceID,
		)
	}

	// The event payload is the Team Bravo Health structure.
	var health models.Health
	payloadBytes, err := json.Marshal(evt.Payload)
	if err != nil {
		t.Fatalf("failed to marshal event payload: %v", err)
	}

	if err := json.Unmarshal(payloadBytes, &health); err != nil {
		t.Fatalf("failed to unmarshal event payload: %v", err)
	}

	if health.Status != "" || health.Version != "" {
		t.Errorf(
			"expected blank status/version, got status=%q version=%q",
			health.Status,
			health.Version,
		)
	}

	if health.Service != sim.ScenarioName {
		t.Errorf(
			"expected service %q, got %q",
			sim.ScenarioName,
			health.Service,
		)
	}
}

func TestStartSimulation_GeneratesTraceIDWhenMissing(t *testing.T) {
	m, pub, _ := newTestManager()

	sim, err := m.StartSimulation(
		"high-cpu",
		StartOptions{},
		"test-user",
		"req-generated-trace",
		"",
	)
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

	evt := msgs[0].event

	if evt.TraceID != sim.TraceID {
		t.Fatalf(
			"expected published TraceID %q, got %q",
			sim.TraceID,
			evt.TraceID,
		)
	}
}

func TestStartSimulation_UnknownScenario(t *testing.T) {
	m, _, _ := newTestManager()

	_, err := m.StartSimulation(
		"not-a-real-scenario",
		StartOptions{},
		"test-user",
		"req-2",
		"trace-2",
	)

	if err != ErrScenarioNotFound {
		t.Fatalf("expected ErrScenarioNotFound, got %v", err)
	}
}

func TestStartSimulation_DisallowedParam(t *testing.T) {
	m, _, _ := newTestManager()

	_, err := m.StartSimulation(
		"high-cpu",
		StartOptions{
			Params: map[string]interface{}{
				"totallyBogus": 1,
			},
		},
		"test-user",
		"req-3",
		"trace-3",
	)

	if !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam, got %v", err)
	}
}

func TestStartSimulation_InvalidSchedule(t *testing.T) {
	m, _, _ := newTestManager()

	past := time.Now().Add(-time.Hour)

	_, err := m.StartSimulation(
		"high-cpu",
		StartOptions{
			ScheduledFor: &past,
		},
		"test-user",
		"req-4",
		"trace-4",
	)

	if err != ErrInvalidSchedule {
		t.Fatalf("expected ErrInvalidSchedule, got %v", err)
	}
}

func TestGetAndListSimulations(t *testing.T) {
	m, _, _ := newTestManager()

	sim, err := m.StartSimulation(
		"high-cpu",
		StartOptions{},
		"test-user",
		"req-5",
		"trace-5",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, exists := m.GetSimulation(sim.SimulationID)
	if !exists {
		t.Fatal("expected to find the simulation we just started")
	}

	if got.SimulationID != sim.SimulationID {
		t.Errorf(
			"expected matching SimulationID, got %q vs %q",
			got.SimulationID,
			sim.SimulationID,
		)
	}

	all := m.ListSimulations()
	if len(all) != 1 {
		t.Errorf("expected 1 simulation in the list, got %d", len(all))
	}
}

func TestCancelSimulation(t *testing.T) {
	m, _, _ := newTestManager()

	sim, err := m.StartSimulation(
		"high-cpu",
		StartOptions{},
		"test-user",
		"req-6",
		"trace-6",
	)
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

	sim, err := m.StartSimulation(
		"high-cpu",
		StartOptions{
			ProfileID: "prof-abc",
			PlanID:    "plan-xyz",
		},
		"test-user",
		"req-7",
		"trace-7",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sim.ProfileID != "prof-abc" || sim.PlanID != "plan-xyz" {
		t.Errorf(
			"expected ProfileID/PlanID to pass through, got %q/%q",
			sim.ProfileID,
			sim.PlanID,
		)
	}
}

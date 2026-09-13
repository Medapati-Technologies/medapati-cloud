package simulator

import (
	"log"
	"time"

	"github.com/Medapati-Technologies/medapati-cloud/internal/catalog"
	"github.com/Medapati-Technologies/medapati-cloud/internal/models"
	"github.com/Medapati-Technologies/medapati-cloud/internal/storage"
	"github.com/Medapati-Technologies/medapati-cloud/pkg/events"
)

type Manager struct {
	store storage.SimulationStore
	nc    Publisher
}

func NewManager(store storage.SimulationStore, nc Publisher) *Manager {
	return &Manager{
		store: store,
		nc:    nc,
	}
}

// StartOptions bundles optional configuration for starting a simulation.
type StartOptions struct {
	Params         map[string]interface{}
	ScheduledFor   *time.Time // if set, simulation starts later instead of immediately
	RepeatCount    int        // 0 = run once, N = repeat N additional times
	RepeatInterval int        // ms between repeats

	// ProfileID / PlanID are set when this run originates from a generated
	// Scenario Plan.
	ProfileID string
	PlanID    string

	// TraceID may be supplied by the caller. If empty, Simulation Service
	// generates one when the simulation is created.
	TraceID string
}

func (m *Manager) StartSimulation(
	scenarioID string,
	opts StartOptions,
	initiatedBy string,
	requestID string,
	traceID string,
) (*models.Simulation, error) {

	scenario, exists := catalog.GetScenarioByID(scenarioID)
	if !exists {
		return nil, ErrScenarioNotFound
	}

	finalParams, err := ValidateParams(scenario, opts.Params)
	if err != nil {
		return nil, err
	}

	if opts.ScheduledFor != nil && opts.ScheduledFor.Before(time.Now()) {
		return nil, ErrInvalidSchedule
	}

	durationMs := 30000
	if value, ok := finalParams["durationMs"]; ok {
		if v, ok := value.(int); ok {
			durationMs = v
		}
	}

	state := models.StateRunning
	startedAt := time.Now()

	if opts.ScheduledFor != nil {
		state = models.StateScheduled
		startedAt = *opts.ScheduledFor
	}

	// Use the incoming Trace ID if one exists.
	// Otherwise Simulation Service generates a new Trace ID.
	effectiveTraceID := firstNonEmpty(traceID, opts.TraceID)

	if effectiveTraceID == "" {
		effectiveTraceID = events.NewTraceID()
	}

	simulation := &models.Simulation{
		SimulationID:   models.NewSimulationID(),
		ScenarioID:     scenario.ID,
		ScenarioName:   scenario.Name,
		Category:       scenario.Category,
		Severity:       scenario.Severity,
		State:          state,
		Params:         finalParams,
		StartedAt:      startedAt,
		EstimatedEndAt: startedAt.Add(time.Duration(durationMs) * time.Millisecond),
		ScheduledFor:   opts.ScheduledFor,
		RepeatCount:    opts.RepeatCount,
		RepeatInterval: opts.RepeatInterval,
		CurrentRun:     1,
		IsRecurring:    opts.RepeatCount > 0,
		InitiatedBy:    initiatedBy,
		RequestID:      requestID,
		TraceID:        effectiveTraceID,
		CorrelationID:  "",
		ProfileID:      opts.ProfileID,
		PlanID:         opts.PlanID,
	}

	if err := m.store.Save(simulation); err != nil {
		return nil, err
	}

	if opts.ScheduledFor != nil {
		go m.runScheduled(simulation, durationMs)
	} else {
		m.publishEvents(simulation)
		go m.autoComplete(simulation, durationMs)
	}

	return simulation, nil
}

// runScheduled waits until the scheduled time, flips state to RUNNING,
// publishes the telemetry event, then completes.
func (m *Manager) runScheduled(sim *models.Simulation, durationMs int) {

	wait := time.Until(*sim.ScheduledFor)

	if wait > 0 {
		time.Sleep(wait)
	}

	_ = m.store.UpdateState(
		sim.SimulationID,
		models.StateRunning,
		nil,
	)

	if updated, ok := m.store.Get(sim.SimulationID); ok {
		sim = updated
	}

	m.publishEvents(sim)
	m.autoComplete(sim, durationMs)
}

// autoComplete waits for the simulation to finish, marks it complete,
// then triggers a repeat run if configured.
func (m *Manager) autoComplete(sim *models.Simulation, durationMs int) {

	timeUntilEnd := time.Until(sim.EstimatedEndAt)

	if timeUntilEnd > 0 {
		time.Sleep(timeUntilEnd)
	}

	current, exists := m.store.Get(sim.SimulationID)

	if !exists || current.State != models.StateRunning {
		return
	}

	now := time.Now()

	_ = m.store.UpdateState(
		sim.SimulationID,
		models.StateCompleted,
		&now,
	)

	if sim.IsRecurring && sim.CurrentRun <= sim.RepeatCount {
		go m.scheduleNextRun(sim, durationMs)
	}
}

// scheduleNextRun waits RepeatInterval then kicks off the next run
// of a recurring simulation.
func (m *Manager) scheduleNextRun(prev *models.Simulation, durationMs int) {

	if prev.RepeatInterval > 0 {
		time.Sleep(time.Duration(prev.RepeatInterval) * time.Millisecond)
	}

	next := &models.Simulation{
		SimulationID:   models.NewSimulationID(),
		ScenarioID:     prev.ScenarioID,
		ScenarioName:   prev.ScenarioName,
		Category:       prev.Category,
		Severity:       prev.Severity,
		State:          models.StateRunning,
		Params:         prev.Params,
		StartedAt:      time.Now(),
		EstimatedEndAt: time.Now().Add(time.Duration(durationMs) * time.Millisecond),
		RepeatCount:    prev.RepeatCount,
		RepeatInterval: prev.RepeatInterval,
		CurrentRun:     prev.CurrentRun + 1,
		IsRecurring:    prev.IsRecurring,
		InitiatedBy:    prev.InitiatedBy,
		RequestID:      prev.RequestID,

		// Reuse the same Trace ID for repeat runs.
		TraceID: prev.TraceID,

		// Correlation ID is generated downstream by correlation-service.
		CorrelationID: "",

		ProfileID: prev.ProfileID,
		PlanID:    prev.PlanID,
	}

	if err := m.store.Save(next); err != nil {
		log.Println("❌ Failed to save repeat run:", err)
		return
	}

	m.publishEvents(next)
	m.autoComplete(next, durationMs)
}

// publishEvents publishes only the Team Bravo telemetry event.
//
// The payload contains:
//   - status  = ""
//   - service = ScenarioName
//   - version = ""
//   - traceId = Simulation Trace ID
//
// pkg/events is not modified. The existing canonical events.Event
// envelope and events.New() are used.
func (m *Manager) publishEvents(sim *models.Simulation) {

	if m.nc == nil {
		log.Println(
			"⚠️ NATS not connected — skipping telemetry event publish for",
			sim.SimulationID,
		)
		return
	}

	// Team Bravo event contract.
	// These are kept local because pkg/events cannot be modified.
	const (
		teamBravoEventType = "TelemetryGenerated"
		teamBravoSubject   = "telemetry.generated"
	)

	// Health is the exact payload required by Team Bravo.
	// Trace ID is intentionally included inside the payload because
	// Simulation Service sends the Trace ID to downstream services.
	payload := models.Health{
		Status:  "",
		Service: sim.ScenarioName,
		Version: "",
		TraceID: sim.TraceID,
	}

	// Use the canonical Event type from pkg/events.
	event, err := events.New(
		teamBravoEventType,
		events.SourceSimulationService,
		sim.TraceID,
		"",
		payload,
	)

	if err != nil {
		log.Println("❌ Failed to create telemetry event:", err)
		return
	}

	if err := m.nc.Publish(teamBravoSubject, event); err != nil {
		log.Println("❌ Failed to publish telemetry event:", err)
		return
	}

	log.Println(
		"📤 Published",
		teamBravoEventType,
		"on",
		teamBravoSubject,
		"for simulation",
		sim.SimulationID,
		"(run",
		sim.CurrentRun,
		")",
	)
}

func (m *Manager) GetSimulation(id string) (*models.Simulation, bool) {
	return m.store.Get(id)
}

func (m *Manager) ListSimulations() []*models.Simulation {
	return m.store.GetAll()
}

func (m *Manager) CancelSimulation(id string) bool {

	simulation, exists := m.store.Get(id)

	if !exists {
		return false
	}

	if simulation.State == models.StateRunning ||
		simulation.State == models.StateScheduled {

		now := time.Now()

		_ = m.store.UpdateState(
			id,
			models.StateCancelled,
			&now,
		)
	}

	return true
}

// firstNonEmpty returns the first non-empty string,
// or "" if all are empty.
func firstNonEmpty(values ...string) string {

	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}
package models

import "time"

type SimulationState string

const (
	StatePending   SimulationState = "PENDING"
	StateScheduled SimulationState = "SCHEDULED"
	StateRunning   SimulationState = "RUNNING"
	StateCompleted SimulationState = "COMPLETED"
	StateFailed    SimulationState = "FAILED"
	StateCancelled SimulationState = "CANCELLED"
)

type Simulation struct {
	SimulationID string                 `json:"simulationId"`
	ScenarioID   string                 `json:"scenarioId"`
	ScenarioName string                 `json:"scenarioName"`
	Category     string                 `json:"category"`
	Severity     string                 `json:"severity"`
	State        SimulationState        `json:"state"`
	Params       map[string]interface{} `json:"params"`

	StartedAt      time.Time  `json:"startedAt"`
	EstimatedEndAt time.Time  `json:"estimatedEndAt"`
	CompletedAt    *time.Time `json:"completedAt,omitempty"`

	// Scheduling
	ScheduledFor *time.Time `json:"scheduledFor,omitempty"`

	// Repetition
	RepeatCount    int  `json:"repeatCount,omitempty"`      // how many times to repeat (0 = run once)
	RepeatInterval int  `json:"repeatIntervalMs,omitempty"` // gap between repeats in ms
	CurrentRun     int  `json:"currentRun"`                 // which run number this is (1-indexed)
	IsRecurring    bool `json:"isRecurring"`

	InitiatedBy string `json:"initiatedBy"`
	RequestID   string `json:"requestId"`

	// TraceID follows this simulation across services. If the caller does not
	// provide X-Trace-Id, Simulation Service generates one before publishing
	// the NATS event and reuses it for repeat runs.
	TraceID string `json:"traceId"`

	// CorrelationID links this simulation's published events (and every
	// downstream event caused by it) together across the platform. It is
	// generated once per root simulation and carried through repeats.
	CorrelationID string `json:"correlationId"`

	// ProfileID / PlanID are set when the simulation was started from a
	// generated Scenario Plan (see internal/scenario), and are empty for
	// ad-hoc simulations started directly against the catalog.
	ProfileID string `json:"profileId,omitempty"`
	PlanID    string `json:"planId,omitempty"`
}

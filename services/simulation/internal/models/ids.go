package models

import "github.com/google/uuid"

const (
	EventIDPrefix       = "evt-"
	TraceIDPrefix       = "trace-"
	CorrelationIDPrefix = "corr-"
	SimulationIDPrefix  = "sim-"
	ProfileIDPrefix     = "prof-"
	PlanIDPrefix        = "plan-"
)

func NewSimulationID() string { return SimulationIDPrefix + uuid.New().String() }
func NewProfileID() string    { return ProfileIDPrefix + uuid.New().String() }
func NewPlanID() string       { return PlanIDPrefix + uuid.New().String() }

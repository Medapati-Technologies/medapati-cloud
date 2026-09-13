package models

import "time"

// ScenarioPlanStatus tracks whether a generated plan has been executed yet.
type ScenarioPlanStatus string

const (
	PlanStatusReady    ScenarioPlanStatus = "READY"
	PlanStatusExecuted ScenarioPlanStatus = "EXECUTED"
)

// ScenarioPlan is the output of Failure Scenario Generation: a Simulation
// Profile combined with its referenced Failure Catalog entry, producing a
// single, fully-resolved set of parameters that the Failure Execution
// Engine can run directly via ExecutePlan.
type ScenarioPlan struct {
	PlanID      string                 `json:"planId"`
	ProfileID   string                 `json:"profileId"`
	CatalogID   string                 `json:"catalogId"`
	Name        string                 `json:"name"`
	Category    string                 `json:"category"`
	Subcategory string                 `json:"subcategory"`
	Severity    string                 `json:"severity"`
	FinalParams map[string]interface{} `json:"finalParams"`

	RepeatCount    int `json:"repeatCount,omitempty"`
	RepeatInterval int `json:"repeatIntervalMs,omitempty"`

	Status ScenarioPlanStatus `json:"status"`

	GeneratedBy string    `json:"generatedBy"`
	GeneratedAt time.Time `json:"generatedAt"`
}

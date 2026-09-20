package models

import "time"

type ValidationStatus string

// A RecoveryStarted event creates an in-progress record until completion.
const (
	// StatusPassed keeps the internal check terminology; the API/event value is "success".
	StatusPassed     ValidationStatus = "success"
	StatusFailed     ValidationStatus = "failed"
	StatusInProgress ValidationStatus = "in_progress"
)

// CheckResult captures the outcome of a single validation check.
type CheckResult struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
}

// Validation is the persisted record of a single validation run.
type Validation struct {
	// TraceID identifies the validation. It originates at simulation-service
	// and is propagated unchanged; this service never mints one.
	TraceID     string           `json:"traceId"`
	RecoveryID  string           `json:"recoveryId"`
	IncidentID  string           `json:"incidentId"`
	ServiceName string           `json:"serviceName"`
	Status      ValidationStatus `json:"status"`
	Checks      []CheckResult    `json:"checks"`
	Message     string           `json:"message,omitempty"`

	ValidatedAt time.Time `json:"validatedAt"`

	InitiatedBy string `json:"initiatedBy,omitempty"`
	RequestID   string `json:"requestId,omitempty"`
}

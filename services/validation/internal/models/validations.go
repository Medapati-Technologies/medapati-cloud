package models

import "time"

type ValidationStatus string

const (
	StatusPassed  ValidationStatus = "passed"
	StatusFailed  ValidationStatus = "failed"
	StatusPending ValidationStatus = "pending"
)

// CheckResult captures the outcome of a single validation check
// (e.g. "health-endpoint", "dependency-connectivity").
type CheckResult struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
}

// Validation is the persisted record of a single validation run,
// stored in the "validations" table (owned by validation-service, per
// the shared contracts reference section 8).
type Validation struct {
	ValidationID string           `json:"validationId"`
	RecoveryID   string           `json:"recoveryId"`
	IncidentID   string           `json:"incidentId"`
	ServiceName  string           `json:"serviceName"`
	Status       ValidationStatus `json:"status"`
	Checks       []CheckResult    `json:"checks"`
	Message      string           `json:"message,omitempty"`

	ValidatedAt time.Time `json:"validatedAt"`

	InitiatedBy string `json:"initiatedBy,omitempty"`
	RequestID   string `json:"requestId,omitempty"`
}

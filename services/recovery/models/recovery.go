package models

import "time"

type Recovery struct {
	RecoveryID    string     `json:"recovery_id"`
	WorkflowID    string     `json:"workflow_id"`
	IncidentID    string     `json:"incident_id"`
	CorrelationID string     `json:"correlation_id,omitempty"`
	Status        string     `json:"status"`
	StartedAt     time.Time  `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	Error         string     `json:"error,omitempty"`
}

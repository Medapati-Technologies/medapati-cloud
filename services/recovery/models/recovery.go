package models

import "time"

type Recovery struct {
	RecoveryID    string     `json:"recoveryId"`
	IncidentID    string     `json:"incidentId"`
	CorrelationID string     `json:"correlationId"`
	ServiceName   string     `json:"serviceName"`
	Strategy      string     `json:"strategy"`
	Status        string     `json:"status"`
	StartedAt     time.Time  `json:"startedAt"`
	CompletedAt   *time.Time `json:"completedAt,omitempty"`
}
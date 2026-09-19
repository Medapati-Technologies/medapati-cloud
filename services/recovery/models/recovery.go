package models

import "time"

const (
	StatusRecovering = "recovering"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
)

// Recovery represents one recovery execution.
type Recovery struct {
	RecoveryID    string     `json:"recoveryId"`
	WorkflowID    string     `json:"workflowId"`
	IncidentID    string     `json:"incidentId"`
	ServiceName   string     `json:"serviceName"`
	TraceID       string     `json:"traceId"`
	CorrelationID string     `json:"correlationId,omitempty"`

	Action string `json:"action"`
	Target string `json:"target"`

	Status string `json:"status"`
	Attempt int `json:"attempt"`

	StartedAt   time.Time  `json:"startedAt"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
	Error       string     `json:"error,omitempty"`
}

// RecoveryPayload is the payload sent with RecoveryStarted
// and RecoveryCompleted events.
type RecoveryPayload struct {
	RecoveryID    string `json:"recoveryId"`
	WorkflowID    string `json:"workflowId"`
	IncidentID    string `json:"incidentId"`
	ServiceName   string `json:"serviceName"`
	TraceID       string `json:"traceId,omitempty"`
	CorrelationID string `json:"correlationId,omitempty"`
	Action        string `json:"action,omitempty"`
	Target        string `json:"target,omitempty"`
	Status        string `json:"status"`
	Attempt       int    `json:"attempt"`
	Error         string `json:"error,omitempty"`
}
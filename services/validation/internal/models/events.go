package models

// Subject and EventType constants live in pkg/events; do not redeclare them here.
const (
	// Kept locally: this identifies this service, it is not a shared value.
	ValidationSource = "validation-service"
)

// RecoveryPayload is the subset of recovery-service's payload we read; we do not own it.
type RecoveryPayload struct {
	RecoveryID  string `json:"recoveryId"`
	IncidentID  string `json:"incidentId"`
	ServiceName string `json:"serviceName"`
	WorkflowID  string `json:"workflowId,omitempty"`
	InitiatedBy string `json:"initiatedBy,omitempty"`
	RequestID   string `json:"requestId,omitempty"`
}

// ValidationPayload fills the Payload field of the shared events.Event envelope.
type ValidationPayload struct {
	ValidationID string        `json:"validationId"`
	RecoveryID   string        `json:"recoveryId"`
	IncidentID   string        `json:"incidentId"`
	ServiceName  string        `json:"serviceName"`
	Status       string        `json:"status"` // "passed" or "failed"
	Checks       []CheckResult `json:"checks"`
	Message      string        `json:"message,omitempty"`
	RequestID    string        `json:"requestId,omitempty"`
}

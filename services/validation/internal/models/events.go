package models

// Subject and EventType constants live in pkg/events; do not redeclare them here.
const (
	// Kept locally: this identifies this service, it is not a shared value.
	ValidationSource = "validation-service"
)

// RecoveryStep preserves step data supplied by recovery-service.
// Validation stores it on RecoveryPayload but does not inspect it.
type RecoveryStep map[string]any

// RecoveryPayload is the subset of recovery-service's payload we read; we do not own it.
type RecoveryPayload struct {
	RecoveryID  string          `json:"recoveryId"`
	IncidentID  string          `json:"incidentId"`
	Target      string          `json:"target"` // Recovery identifies the service here.
	WorkflowID  string          `json:"workflowId,omitempty"`
	TraceID     string          `json:"traceId,omitempty"`
	Status      string          `json:"status"`
	Error       string          `json:"error,omitempty"`
	InitiatedBy string          `json:"initiatedBy,omitempty"`
	RequestID   string          `json:"requestId,omitempty"`
	Steps       []*RecoveryStep `json:"steps,omitempty"`
}

// ValidationPayload fills the Payload field of the shared events.Event envelope.
type ValidationPayload struct {
	// TraceID is not repeated here: it already travels on the Event envelope,
	// and consumers read it from there.
	RecoveryID       string        `json:"recoveryId"`
	IncidentID       string        `json:"incidentId"`
	ServiceName      string        `json:"serviceName"`
	ValidationStatus string        `json:"validationStatus"` // "success" or "failed"
	Checks           []CheckResult `json:"checks"`
	Message          string        `json:"message,omitempty"`
	RequestID        string        `json:"requestId,omitempty"`
}

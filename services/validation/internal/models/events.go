package models

// Per the Medapati Cloud shared keywords/contracts reference (sections 2/3):
//
//	Consumes:
//	  RecoveryStarted / RecoveryCompleted  <-  recovery-service  on "events.recovery"
//	Produces:
//	  ValidationCompleted  ->  incident-service, replay-service  on "events.validation"
const (
	// Subjects
	RecoverySubject   = "events.recovery"   // consumed
	ValidationSubject = "events.validation" // produced

	// Event types this service consumes (published by recovery-service)
	RecoveryStartedEventType   = "RecoveryStarted"
	RecoveryCompletedEventType = "RecoveryCompleted"

	// Event type this service produces
	ValidationEventType = "ValidationCompleted"

	// Source string for this service (Event.Source)
	ValidationSource = "validation-service"
)

// RecoveryPayload is the subset of recovery-service's event payload that
// validation-service needs. It is decoded out of the shared Event's
// Payload field — validation-service does not own this shape and only
// reads the fields it depends on.
type RecoveryPayload struct {
	RecoveryID  string `json:"recoveryId"`
	IncidentID  string `json:"incidentId"`
	ServiceName string `json:"serviceName"`
	WorkflowID  string `json:"workflowId,omitempty"`
	InitiatedBy string `json:"initiatedBy,omitempty"`
	RequestID   string `json:"requestId,omitempty"`
}

// ValidationPayload is the validation-specific data carried inside the
// shared Event's Payload field when validation-service publishes
// ValidationCompleted. It is NOT a standalone event struct — per the
// shared contract, every published event must use the single
// medapati-cloud/pkg/events.Event envelope; this only fills its Payload.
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

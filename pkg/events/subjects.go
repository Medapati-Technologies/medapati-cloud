package events

// subjects.go
//
// Two things live here, and they must stay in sync with each other and
// with the lifecycle: NATS subject constants and EventType constants.

// NATS subject constants — lowercase, dot-delimited, matching
// Architecture Spec §6.3. These are transport addresses: what a service
// subscribes to on NATS.
const (
	SubjectFailureSimulated     = "failure.simulated"
	SubjectTelemetryGenerated   = "telemetry.generated"
	SubjectDetectionCreated     = "detection.created"
	SubjectCorrelationCompleted = "correlation.completed"
	SubjectIncidentCreated      = "incident.created"
	SubjectImpactAssessed       = "impact.assessed"
	SubjectWorkflowSelected     = "workflow.selected"
	SubjectRecoveryCompleted    = "recovery.completed"
	SubjectValidationCompleted  = "validation.completed"
	SubjectReplayRecorded       = "replay.recorded"
)

const (
	SourceSimulationService = "simulation-service"
)

// EventType constants — PascalCase, matching the Blueprint's per-service
// Produces lists (§8), used to populate Event.EventType. These are
// payload-level identifiers: what an event *is*, independent of which
// subject it was published on.
const (
	EventTypeFailureSimulated    = "FailureSimulated"
	EventTypeTelemetryReceived   = "TelemetryReceived"
	EventTypeDetectionCreated    = "DetectionCreated"
	EventTypeCorrelationCreated  = "CorrelationCreated"
	EventTypeIncidentCreated     = "IncidentCreated"
	EventTypeIncidentUpdated     = "IncidentUpdated"
	EventTypeIncidentResolved    = "IncidentResolved"
	EventTypeImpactCalculated    = "ImpactCalculated"
	EventTypeWorkflowStarted     = "WorkflowStarted"
	EventTypeWorkflowCompleted   = "WorkflowCompleted"
	EventTypeRecoveryStarted     = "RecoveryStarted"
	EventTypeRecoveryCompleted   = "RecoveryCompleted"
	EventTypeValidationCompleted = "ValidationCompleted"
)

// SubjectForEventType returns the NATS subject a given EventType should
// be published on, so producers never hardcode subject strings inline.
//
// NOTE: several EventTypes share a subject (coarser transport address,
// finer payload state). Subscribers on a shared subject must switch on
// EventType to distinguish lifecycle stage. Confirm this mapping against
// team agreement before relying on it — it's a best-effort reconciliation
// of the two lists in this file, not something the spec states explicitly.
func SubjectForEventType(eventType string) (string, bool) {
	switch eventType {
	case EventTypeFailureSimulated:
		return SubjectFailureSimulated, true
	case EventTypeTelemetryReceived:
		return SubjectTelemetryGenerated, true
	case EventTypeDetectionCreated:
		return SubjectDetectionCreated, true
	case EventTypeCorrelationCreated:
		return SubjectCorrelationCompleted, true
	case EventTypeIncidentCreated, EventTypeIncidentUpdated, EventTypeIncidentResolved:
		return SubjectIncidentCreated, true
	case EventTypeImpactCalculated:
		return SubjectImpactAssessed, true
	case EventTypeWorkflowStarted, EventTypeWorkflowCompleted:
		return SubjectWorkflowSelected, true
	case EventTypeRecoveryStarted, EventTypeRecoveryCompleted:
		return SubjectRecoveryCompleted, true
	case EventTypeValidationCompleted:
		return SubjectValidationCompleted, true
	default:
		return "", false
	}
}

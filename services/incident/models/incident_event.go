package models

import "time"

type IncidentState string

const (
	StateOpen          IncidentState = "OPEN"
	StateInvestigating IncidentState = "INVESTIGATING"
	StateRecovering    IncidentState = "RECOVERING"
	StateResolved      IncidentState = "RESOLVED"
)

type Incident struct {
	IncidentID       string           `json:"incidentId"`
	TraceID          string           `json:"traceId"`
	CorrelationID    string           `json:"correlationId,omitempty"`
	State            IncidentState    `json:"state"`
	CreatedAt        time.Time        `json:"createdAt"`
	CorrelationEvent CorrelationEvent `json:"correlationEvent"`

	// NEW: Evidence Management for Sprint 05-07
	Evidence []EvidenceItem `json:"evidence"`
}

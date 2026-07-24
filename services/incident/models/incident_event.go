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
	TraceID          string           `json:"traceId"`                 // REQUIRED: Propagated
	CorrelationID    string           `json:"correlationId,omitempty"` // REQUIRED at this stage: Propagated
	State            IncidentState    `json:"state"`
	CreatedAt        time.Time        `json:"createdAt"`
	CorrelationEvent CorrelationEvent `json:"correlationEvent"`
}

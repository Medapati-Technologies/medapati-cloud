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
	State            IncidentState    `json:"state"`
	CreatedAt        time.Time        `json:"createdAt"`
	CorrelationEvent CorrelationEvent `json:"correlationEvent"`
}

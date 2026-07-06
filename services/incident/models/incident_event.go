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
	IncidentID       string
	State            IncidentState
	CreatedAt        time.Time
	CorrelationEvent CorrelationEvent
}

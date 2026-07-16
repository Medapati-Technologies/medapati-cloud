package models

import (
	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

// ReplayTimeline represents the replay timeline generated
// for a replay request.
//
// It is a response model only and is not mapped to any database table.
// The Replay Service builds this model dynamically from the collected
// events belonging to an incident.
type ReplayTimeline struct {
	CorrelationID string         `json:"correlation_id"`
	IncidentID    string         `json:"incident_id"`
	StartTime     string         `json:"start_time"`
	EndTime       string         `json:"end_time"`
	TotalEvents   int            `json:"total_events"`
	Events        []events.Event `json:"events"`
}
   



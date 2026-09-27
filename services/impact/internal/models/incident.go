package models

import "time"

type Incident struct {
	IncidentID       string    `json:"incident_id"`
	BusinessImpact   int       `json:"business_impact"`
	ServicesAffected int       `json:"services_affected"`
	UsersAffected    int       `json:"users_affected"`
	CreatedAt        time.Time `json:"created_at"`
}

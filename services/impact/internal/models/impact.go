package models

import "time"

type Impact struct {
	ID               string    `json:"id"`
	IncidentID       string    `json:"incident_id"`
	Severity         string    `json:"severity"`
	BusinessImpact   int       `json:"business_impact"`
	ServicesAffected int       `json:"services_affected"`
	UsersAffected    int       `json:"users_affected"`
	CalculatedScore  float64   `json:"calculated_score"`
	CreatedAt        time.Time `json:"created_at"`
}

package models

type ImpactRequest struct {
	IncidentID       string `json:"incident_id"`
	BusinessImpact   int    `json:"business_impact"`
	ServicesAffected int    `json:"services_affected"`
	UsersAffected    int    `json:"users_affected"`
}

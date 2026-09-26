package model

// Impact represents the impact analysis record.
type Impact struct {
	IncidentID       string   `json:"incident_id"`
	FailedService    string   `json:"failed_service"`
	AffectedServices []string `json:"affected_services"`
	Severity         string   `json:"severity"`
	Status           string   `json:"status"`
}

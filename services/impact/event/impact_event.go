package event

// ImpactCalculatedEvent represents the event published after impact analysis.
type ImpactCalculatedEvent struct {
	IncidentID       string   `json:"incident_id"`
	FailedService    string   `json:"failed_service"`
	AffectedServices []string `json:"affected_services"`
	Severity         string   `json:"severity"`
}

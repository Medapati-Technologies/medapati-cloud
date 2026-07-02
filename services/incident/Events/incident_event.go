package events

// NATS Subjects
const (
	IncidentCreatedSubject  = "incident.created"
	IncidentUpdatedSubject  = "incident.updated"
	IncidentResolvedSubject = "incident.resolved"
)

// IncidentCreated Event
type IncidentCreated struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// IncidentUpdated Event
type IncidentUpdated struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// IncidentResolved Event
type IncidentResolved struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

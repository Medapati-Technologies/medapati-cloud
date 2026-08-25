package engine

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
)

// IncidentEngine holds the in-memory storage and business logic
type IncidentEngine struct {
	incidents map[string]models.Incident
	mu        sync.RWMutex
}

// NewIncidentEngine creates and initializes a new IncidentEngine
func NewIncidentEngine() *IncidentEngine {
	return &IncidentEngine{
		incidents: make(map[string]models.Incident),
	}
}

// CreateIncident generates a new incident and saves it to memory
func (ie *IncidentEngine) CreateIncident(event models.CorrelationEvent) models.Incident {
	incident := models.Incident{
		IncidentID:       "inc-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		TraceID:          event.TraceID,
		CorrelationID:    event.CorrelationID,
		State:            models.StateOpen,
		CreatedAt:        time.Now(),
		CorrelationEvent: event,
		Evidence:         []models.EvidenceItem{}, // Initialize empty evidence slice
	}

	// Lock and save
	ie.mu.Lock()
	ie.incidents[incident.IncidentID] = incident
	ie.mu.Unlock()

	fmt.Printf("✅ Incident created: %s (Trace: %s, Correlation: %s)\n",
		incident.IncidentID, incident.TraceID, incident.CorrelationID)

	return incident
}

// GetIncident retrieves a single incident by ID
func (ie *IncidentEngine) GetIncident(incidentID string) (models.Incident, error) {
	ie.mu.RLock()
	defer ie.mu.RUnlock()

	incident, exists := ie.incidents[incidentID]
	if !exists {
		return models.Incident{}, fmt.Errorf("incident %s not found", incidentID)
	}
	return incident, nil
}

// GetAllIncidents retrieves all incidents
func (ie *IncidentEngine) GetAllIncidents() []models.Incident {
	ie.mu.RLock()
	defer ie.mu.RUnlock()

	var incidents []models.Incident
	for _, inc := range ie.incidents {
		incidents = append(incidents, inc)
	}
	return incidents
}

// AddEvidence appends a new piece of evidence to an existing incident
func (ie *IncidentEngine) AddEvidence(incidentID string, evidence models.EvidenceItem) error {
	ie.mu.Lock()
	defer ie.mu.Unlock()

	incident, exists := ie.incidents[incidentID]
	if !exists {
		return fmt.Errorf("incident %s not found", incidentID)
	}

	incident.Evidence = append(incident.Evidence, evidence)
	ie.incidents[incidentID] = incident
	return nil
}

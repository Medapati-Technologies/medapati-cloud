package engine

import (
	"fmt"
	"strconv"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
	"gorm.io/gorm"
)

type IncidentEngine struct {
	db *gorm.DB
}

func NewIncidentEngine(db *gorm.DB) *IncidentEngine {
	return &IncidentEngine{db: db}
}

func (ie *IncidentEngine) CreateIncident(event models.CorrelationEvent) models.Incident {
	// ✅ Use snake_case keys to perfectly match the Correlation Service's payload
	eventMap := models.JSONMap{
		"event_id":       event.EventID,
		"event_type":     event.EventType,
		"trace_id":       event.TraceID,
		"correlation_id": event.CorrelationID,
		"timestamp":      event.Timestamp,
		"source":         event.Source,
		"payload":        event.Payload,
	}

	incident := models.Incident{
		IncidentID:       "inc-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		TraceID:          event.TraceID,
		CorrelationID:    event.CorrelationID,
		State:            models.StateOpen,
		CreatedAt:        time.Now(),
		CorrelationEvent: eventMap,
	}

	fmt.Printf("🔍 DEBUG: Creating incident with EventID: %s\n", event.EventID)

	result := ie.db.Create(&incident)
	if result.Error != nil {
		fmt.Printf("❌ Failed to create incident: %v\n", result.Error)
		return models.Incident{}
	}

	fmt.Printf("✅ Incident created: %s\n", incident.IncidentID)
	return incident
}

func (ie *IncidentEngine) GetIncident(incidentID string) (models.Incident, error) {
	var incident models.Incident
	result := ie.db.First(&incident, "incident_id = ?", incidentID)
	if result.Error != nil {
		return models.Incident{}, fmt.Errorf("incident not found: %s", incidentID)
	}
	return incident, nil
}

func (ie *IncidentEngine) GetAllIncidents() []models.Incident {
	var incidents []models.Incident
	ie.db.Find(&incidents)
	return incidents
}

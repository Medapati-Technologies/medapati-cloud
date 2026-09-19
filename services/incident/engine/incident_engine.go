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
	incident := models.Incident{
		IncidentID:    "inc-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		TraceID:       event.TraceID,
		CorrelationID: event.CorrelationID,
		State:         models.StateOpen,
		CreatedAt:     time.Now(),
		CorrelationEvent: models.CorrelationEventWithJSON{
			EventID:       event.EventID,
			EventType:     event.EventType,
			TraceID:       event.TraceID,
			CorrelationID: event.CorrelationID,
			Timestamp:     event.Timestamp,
			Source:        event.Source,
			Payload:       event.Payload,
		},
	}
	result := ie.db.Create(&incident)
	if result.Error != nil {
		fmt.Printf("❌ Failed to create incident: %v\n", result.Error)
		return models.Incident{}
	}
	fmt.Printf("✅ Incident created in DB: %s\n", incident.IncidentID)
	return incident
}

func (ie *IncidentEngine) GetIncident(incidentID string) (models.Incident, error) {
	var incident models.Incident
	result := ie.db.First(&incident, "incident_id = ?", incidentID)
	if result.Error != nil {
		return models.Incident{}, fmt.Errorf("incident %s not found", incidentID)
	}
	return incident, nil
}

func (ie *IncidentEngine) GetAllIncidents() []models.Incident {
	var incidents []models.Incident
	ie.db.Find(&incidents)
	return incidents
}

func (ie *IncidentEngine) AddEvidence(incidentID string, evidence models.EvidenceItem) error {
	var incident models.Incident
	if err := ie.db.First(&incident, "incident_id = ?", incidentID).Error; err != nil {
		return fmt.Errorf("incident %s not found", incidentID)
	}
	evidence.IncidentID = incidentID
	return ie.db.Create(&evidence).Error
}

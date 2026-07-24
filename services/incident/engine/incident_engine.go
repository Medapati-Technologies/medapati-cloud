package engine

import (
	"fmt"
	"strconv"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
)

func NewIncidentID() string {
	return "inc-" + strconv.FormatInt(time.Now().UnixNano(), 10)
}

func CreateIncident(event models.CorrelationEvent) models.Incident {
	incident := models.Incident{
		IncidentID:       NewIncidentID(),
		TraceID:          event.TraceID,
		CorrelationID:    event.CorrelationID,
		State:            models.StateOpen,
		CreatedAt:        time.Now(),
		CorrelationEvent: event,
	}

	fmt.Printf("✅ Incident created: %s (Trace: %s, Correlation: %s)\n",
		incident.IncidentID, incident.TraceID, incident.CorrelationID)

	return incident
}

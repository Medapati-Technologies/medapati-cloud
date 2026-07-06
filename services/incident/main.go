package main

import (
	"fmt"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
)

func main() {
	fmt.Println("Incident service running....")

	correlationEvent := models.CorrelationEvent{
		CorrelationID: "corr-x9y8z7w6-v5u4-3210-tsr-qp0987654321",
		EventType:     "High cpu usage.",
		Timestamp:     time.Now(),
		Source:        "CorrelationService",
		Payload:       85.0,
	}

	incident := engine.CreateIncident(correlationEvent)

	fmt.Printf(
		"IncidentID        = %s\nState             = %s\nCreatedAt         = %v\nCorrelationEvent  = %s (%s)\n",
		incident.IncidentID,
		incident.State,
		incident.CreatedAt,
		incident.CorrelationEvent.EventID,
		incident.CorrelationEvent.EventType,
	)
}

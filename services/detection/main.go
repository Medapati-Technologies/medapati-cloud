package main

import (
	"fmt"

	"github.com/medapati-cloud/medapati-cloud/services/detection/engine"
	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
)

func main() {
	fmt.Println("Detection service running....")

	telemetry := models.Telemetry{
		CPUusage:    85,
		MemoryUsage: 95,
		ErrorRate:   6,
		Service:     true,
	}

	events := engine.Evaluate(telemetry)

	if len(events) == 0 {
		fmt.Println("No Detection events generated")
		return
	}

	for _, event := range events {
		fmt.Printf(
			"EventID = %s\nEventType = %s\nSource = %s\nTimestamp = %v\nCorrelationID = %s\nPayload = %f\n\n",
			event.EventID,
			event.EventType,
			event.Source,
			event.Timestamp,
			event.CorrelationID,
			event.Payload,
		)
	}
}

package nats

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
	"github.com/nats-io/nats.go"
)

// NatsSubscriber handles all incoming NATS messages
type NatsSubscriber struct {
	Conn   *nats.Conn
	Engine *engine.IncidentEngine
}

// NewNatsSubscriber creates a new subscriber instance
func NewNatsSubscriber(conn *nats.Conn, eng *engine.IncidentEngine) *NatsSubscriber {
	return &NatsSubscriber{
		Conn:   conn,
		Engine: eng,
	}
}

// SubscribeToCorrelation listens for correlation.completed events
func (s *NatsSubscriber) SubscribeToCorrelation(publisher *NatsPublisher) error {
	_, err := s.Conn.Subscribe("correlation.completed", func(msg *nats.Msg) {
		log.Print("📥 Received correlation.completed event")

		// 1. Parse the incoming payload
		var req models.CorrelationEvent
		if err := json.Unmarshal(msg.Data, &req); err != nil {
			log.Printf("❌ Error parsing NATS message: %v", err)
			return
		}

		// 2. Create the incident using the Engine
		incident := s.Engine.CreateIncident(req)

		// 3. Auto-create DETECTION evidence from the payload
		// Note: Since Payload is interface{}, we must cast it to a map to read it
		if payloadMap, ok := req.Payload.(map[string]interface{}); ok {
			if ids, ok := payloadMap["detectionIds"].([]interface{}); ok {
				// Add a small delay to ensure incident is committed
				time.Sleep(10 * time.Millisecond)

				for _, id := range ids {
					detectionID := fmt.Sprintf("%v", id)

					evidence := models.EvidenceItem{
						ID:          fmt.Sprintf("evd-%d", time.Now().UnixNano()),
						IncidentID:  incident.IncidentID,
						DetectionID: detectionID,
						Source:      "detection-service",
						Timestamp:   time.Now().UTC(),
						MetricData:  map[string]interface{}{"detectionId": detectionID, "status": "pending_fetch"},
					}

					// Add evidence to the incident
					if err := s.Engine.AddEvidence(incident.IncidentID, evidence); err != nil {
						log.Printf(" Failed to add evidence for %s: %v", detectionID, err)
					}
				}
			}
		}

		// 4. Trigger the Publisher to notify the platform
		if err := publisher.PublishIncidentCreated(incident); err != nil {
			log.Printf("⚠️ Failed to publish incident.created: %v", err)
		}

		log.Printf("✅ Successfully created incident %s from NATS", incident.IncidentID)
	})

	return err
}

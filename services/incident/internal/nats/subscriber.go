package nats

import (
	"encoding/json"
	"log"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
	"github.com/nats-io/nats.go"
)

type NatsSubscriber struct {
	Conn      *nats.Conn
	Engine    *engine.IncidentEngine
	Publisher *NatsPublisher // Added to allow publishing after creation
}

func NewNatsSubscriber(conn *nats.Conn, eng *engine.IncidentEngine, pub *NatsPublisher) *NatsSubscriber {
	return &NatsSubscriber{
		Conn:      conn,
		Engine:    eng,
		Publisher: pub,
	}
}

// Subscribe listens for events on the given topic
func (s *NatsSubscriber) Subscribe(topic string) error {
	_, err := s.Conn.Subscribe(topic, func(msg *nats.Msg) {
		log.Printf("📥 Received %s event", topic)

		var req models.CorrelationEvent
		if err := json.Unmarshal(msg.Data, &req); err != nil {
			log.Printf("❌ Error parsing NATS message: %v", err)
			return
		}

		// 1. Create the incident
		incident := s.Engine.CreateIncident(req)

		// ✅ REMOVED: All evidence creation logic is gone.
		// The CorrelationID is stored in the incident, and other services will use it to fetch data.

		// 2. Publish the incident.created event
		if s.Publisher != nil {
			if err := s.Publisher.PublishIncidentCreated(incident); err != nil {
				log.Printf("⚠️ Failed to publish incident.created: %v", err)
			}
		}

		log.Printf("✅ Successfully created incident %s from NATS", incident.IncidentID)
	})

	return err
}

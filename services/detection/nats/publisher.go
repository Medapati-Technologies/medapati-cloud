package nats

import (
	"encoding/json"
	"log"

	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
	gonats "github.com/nats-io/nats.go"
)

type Publisher struct {
	nc         *gonats.Conn
	pubSubject string
}

func NewPublisher(nc *gonats.Conn, pubSubject string) *Publisher {
	return &Publisher{
		nc:         nc,
		pubSubject: pubSubject,
	}
}

// Publish iterates through the events and publishes each one individually
// as a single JSON object, preventing the "cannot unmarshal array" error.
func (p *Publisher) Publish(events []models.Event) error {
	if len(events) == 0 {
		return nil
	}

	for _, event := range events {
		// Marshal a SINGLE event, not the whole slice
		data, err := json.Marshal(event)
		if err != nil {
			log.Printf("❌ Failed to marshal detection event: %v", err)
			return err
		}

		// Publish the single event
		if err := p.nc.Publish(p.pubSubject, data); err != nil {
			log.Printf("❌ Failed to publish detection event to %s: %v", p.pubSubject, err)
			return err
		}
	}

	log.Printf("📤 Published %d detection event(s) to subject: %s", len(events), p.pubSubject)
	return nil
}

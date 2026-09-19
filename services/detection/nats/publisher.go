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

func (p *Publisher) Publish(events []models.Event) error {
	if len(events) == 0 {
		return nil
	}

	data, err := json.Marshal(events)
	if err != nil {
		log.Printf("❌ Failed to marshal detection events: %v", err)
		return err
	}

	if err := p.nc.Publish(p.pubSubject, data); err != nil {
		log.Printf("❌ Failed to publish detection events to %s: %v", p.pubSubject, err)
		return err
	}

	log.Printf("📤 Published %d detection event(s) to subject: %s", len(events), p.pubSubject)
	return nil
}

package nats

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
	"github.com/nats-io/nats.go"
)

// SharedEvent strictly matches the shared event package across all services
type SharedEvent struct {
	EventID       string      `json:"event_id"`
	EventType     string      `json:"event_type"`
	Timestamp     time.Time   `json:"timestamp"`
	Source        string      `json:"source"`
	TraceID       string      `json:"trace_id"`
	CorrelationID string      `json:"correlation_id"`
	DetectionID   string      `json:"detection_id,omitempty"` // Omitted as requested
	Payload       interface{} `json:"payload"`
}

// NatsPublisher handles all outgoing NATS messages
type NatsPublisher struct {
	Conn *nats.Conn
}

// NewNatsPublisher initializes the connection to the NATS server
func NewNatsPublisher(url string) (*NatsPublisher, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}

	log.Printf("✅ Connected to NATS server at %s", url)
	return &NatsPublisher{Conn: nc}, nil
}

// PublishIncidentCreated publishes the incident.created event
func (p *NatsPublisher) PublishIncidentCreated(incident models.Incident) error {
	event := SharedEvent{
		EventID:       fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		EventType:     "incident.created",
		Timestamp:     time.Now().UTC(),
		Source:        "Incident Service",
		TraceID:       incident.TraceID,
		CorrelationID: incident.CorrelationID,
		DetectionID:   "", // Skipped/omitted as requested
		Payload: map[string]interface{}{
			"incidentId": incident.IncidentID,
			"service":    incident.CorrelationEvent.Source, // e.g., "payment-service"
			"state":      string(incident.State),
			"createdAt":  incident.CreatedAt,
		},
	}

	jsonData, err := json.Marshal(event)
	if err != nil {
		return err
	}

	log.Printf("📤 Publishing incident.created for %s", incident.IncidentID)
	return p.Conn.Publish("incident.created", jsonData)
}

// ❌ REMOVED: PublishIncidentUpdated function is no longer needed

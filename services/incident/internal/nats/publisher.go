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
	DetectionID   string      `json:"detection_id,omitempty"`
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
	// ✅ Extract service name from payload.service (provided by Correlation Service)
	serviceName := ""
	if incident.CorrelationEvent != nil {
		// 1. Try to get service from payload.service first
		if payload, ok := incident.CorrelationEvent["payload"].(map[string]interface{}); ok {
			if svc, exists := payload["service"]; exists {
				if svcStr, ok := svc.(string); ok {
					serviceName = svcStr
				}
			}
		}

		// 2. Fallback: if not in payload, try root level source
		if serviceName == "" {
			if src, ok := incident.CorrelationEvent["source"].(string); ok {
				serviceName = src
			}
		}
	}

	event := SharedEvent{
		EventID:       fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		EventType:     "incident.created",
		Timestamp:     time.Now().UTC(),
		Source:        "Incident Service",
		TraceID:       incident.TraceID,
		CorrelationID: incident.CorrelationID,
		DetectionID:   "",
		Payload: map[string]interface{}{
			"incidentId": incident.IncidentID,
			"service":    serviceName, // ✅ Now correctly extracts from payload.service
			"state":      string(incident.State),
			"createdAt":  incident.CreatedAt,
		},
	}

	jsonData, err := json.Marshal(event)
	if err != nil {
		return err
	}

	log.Printf("📤 Publishing incident.created for %s (service: %s)", incident.IncidentID, serviceName)
	return p.Conn.Publish("incident.created", jsonData)
}

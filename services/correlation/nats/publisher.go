package nats

import (
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

type Publisher struct {
	conn *nats.Conn
}

func NewPublisher(conn *nats.Conn) *Publisher {
	return &Publisher{
		conn: conn,
	}
}

func (p *Publisher) PublishCorrelation(
	correlation models.Correlation,
) error {

	event := map[string]interface{}{
		"event_type":     "correlation.completed",
		"source":         "correlation-service",
		"trace_id":       correlation.TraceID,
		"correlation_id": correlation.CorrelationID,
		"timestamp":      time.Now().UTC(),
		"payload": map[string]interface{}{
			"detection_ids": correlation.DetectionIDs,
			"service":       correlation.Service,
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.conn.Publish("correlation.completed", data)
}

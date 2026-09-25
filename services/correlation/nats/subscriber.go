package nats

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/service"
)

// ✅ Updated to match the EXACT JSON being published by Detection
type DetectionEvent struct {
	DetectionID string                 `json:"detection_id"`
	TraceID     string                 `json:"trace_id"`
	Timestamp   time.Time              `json:"timestamp,omitempty"`
	Payload     map[string]interface{} `json:"payload"` // ✅ Capture the nested payload
}

type Subscriber struct {
	conn *nats.Conn
}

func NewSubscriber(conn *nats.Conn) *Subscriber {
	return &Subscriber{
		conn: conn,
	}
}

func (s *Subscriber) SubscribeToDetections(
	svc *service.CorrelationService,
	publisher *Publisher,
	eventStore *events.Store,
) error {

	_, err := s.conn.Subscribe(
		"detection.created",
		func(msg *nats.Msg) {

			log.Printf("Received detection event: %s", string(msg.Data))

			var detection DetectionEvent

			if err := json.Unmarshal(msg.Data, &detection); err != nil {
				log.Printf("Failed to decode detection event: %v", err)
				return
			}

			// ✅ Extract service and category from the nested payload map
			serviceStr := ""
			categoryStr := ""

			if svcVal, ok := detection.Payload["service"].(string); ok {
				serviceStr = svcVal
			}
			if catVal, ok := detection.Payload["category"].(string); ok {
				categoryStr = catVal
			}

			// ✅ Validate using the extracted values
			if detection.DetectionID == "" || detection.TraceID == "" || serviceStr == "" || categoryStr == "" {
				log.Println("Invalid detection event: required fields are missing in payload")
				return
			}

			occurredAt := detection.Timestamp
			if occurredAt.IsZero() {
				occurredAt = time.Now().UTC()
			}

			// ✅ Pass the extracted strings to the Correlation service
			input := service.DetectionInput{
				DetectionID: detection.DetectionID,
				TraceID:     detection.TraceID,
				Service:     serviceStr,
				Category:    categoryStr,
				OccurredAt:  occurredAt,
			}

			// Process detection through correlation logic
			correlation, _ := svc.GroupDetection(input)

			log.Printf(
				"Detection %s processed for correlation %s",
				detection.DetectionID,
				correlation.CorrelationID,
			)

			// Publish the complete correlation
			if err := publisher.PublishCorrelation(correlation); err != nil {
				log.Printf("Failed to publish correlation event: %v", err)
				return
			}

			// Store the same event for the /events endpoint
			eventStore.Publish(
				"correlation.completed",
				"correlation-service",
				correlation.TraceID,
				correlation.CorrelationID,
				map[string]interface{}{
					"detection_ids": correlation.DetectionIDs,
					"service":       correlation.Service,
				},
			)

			log.Printf("Published correlation event: %s", correlation.CorrelationID)
		},
	)

	if err != nil {
		return err
	}

	log.Println("Subscribed to NATS subject: detection.created")

	return nil
}

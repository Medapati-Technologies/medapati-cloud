package nats

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/service"
)

type DetectionEvent struct {
	DetectionID string    `json:"detection_id"`
	TraceID     string    `json:"trace_id"`
	Service     string    `json:"service"`
	Category    string    `json:"category"`
	Timestamp   time.Time `json:"timestamp,omitempty"`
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
		"detection.events",
		func(msg *nats.Msg) {

			log.Printf(
				"Received detection event: %s",
				string(msg.Data),
			)

			var detection DetectionEvent

			if err := json.Unmarshal(msg.Data, &detection); err != nil {
				log.Printf(
					"Failed to decode detection event: %v",
					err,
				)
				return
			}

			// Validate required fields
			if detection.DetectionID == "" ||
				detection.TraceID == "" ||
				detection.Service == "" ||
				detection.Category == "" {

				log.Println(
					"Invalid detection event: required fields are missing",
				)
				return
			}

			occurredAt := detection.Timestamp

			if occurredAt.IsZero() {
				occurredAt = time.Now().UTC()
			}

			input := service.DetectionInput{
				DetectionID: detection.DetectionID,
				TraceID:     detection.TraceID,
				Service:     detection.Service,
				Category:    detection.Category,
				OccurredAt:  occurredAt,
			}

			// Process detection through correlation logic
			correlation, _ := svc.GroupDetection(input)

			log.Printf(
				"Detection %s processed for correlation %s",
				detection.DetectionID,
				correlation.CorrelationID,
			)

			/*
				Publish the complete correlation every time.

				This is important because additional detections may be
				added to an existing correlation.

				Example:
				First event  -> [det-101]
				Second event -> [det-101, det-102]
				Third event  -> [det-101, det-102, det-103]
			*/
			if err := publisher.PublishCorrelation(
				correlation,
			); err != nil {

				log.Printf(
					"Failed to publish correlation event: %v",
					err,
				)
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

			log.Printf(
				"Published correlation event: %s",
				correlation.CorrelationID,
			)

			log.Printf(
				"Stored correlation event for /events: %s",
				correlation.CorrelationID,
			)
		},
	)

	if err != nil {
		return err
	}

	log.Println(
		"Subscribed to NATS subject: detection.events",
	)

	return nil
}

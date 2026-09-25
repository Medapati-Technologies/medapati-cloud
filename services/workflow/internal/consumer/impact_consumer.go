package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"
)

const impactCalculatedSubject = "events.impact"

type impactCalculatedPayload struct {
	IncidentID       string    `json:"incidentId"`
	Severity         string    `json:"severity"`
	BlastRadius      int       `json:"blastRadius"`
	AffectedServices []string  `json:"affectedServices"`
	ImpactSummary    string    `json:"impactSummary"`
	DetectedAt       time.Time `json:"detectedAt"`
}

type ImpactConsumer struct {
	nats *sharednats.Client
	svc  service.WorkflowService
	sub  *nats.Subscription
}

func NewImpactConsumer(natsClient *sharednats.Client, svc service.WorkflowService) *ImpactConsumer {
	return &ImpactConsumer{
		nats: natsClient,
		svc:  svc,
	}
}

func (c *ImpactConsumer) Start() error {
	if c.nats == nil || c.nats.Conn == nil {
		return fmt.Errorf("consumer: NATS client is nil")
	}

	sub, err := c.nats.Subscribe(impactCalculatedSubject, c.handleMessage)
	if err != nil {
		return fmt.Errorf("consumer: subscribe to %s: %w", impactCalculatedSubject, err)
	}

	c.sub = sub

	log.Printf("workflow-service: subscribed to %s", impactCalculatedSubject)

	return nil
}

func (c *ImpactConsumer) Stop() error {
	if c.sub == nil {
		return nil
	}

	if err := c.sub.Unsubscribe(); err != nil {
		return fmt.Errorf("consumer: unsubscribe: %w", err)
	}

	c.sub = nil
	return nil
}

func (c *ImpactConsumer) handleMessage(msg *nats.Msg) {
	var event events.Event

	if err := json.Unmarshal(msg.Data, &event); err != nil {
		log.Printf("workflow-service: failed to decode impact event: %v", err)
		return
	}

	c.handle(event)
}

func (c *ImpactConsumer) handle(event events.Event) {
	var payload impactCalculatedPayload

	payloadBytes, err := json.Marshal(event.Payload)
	if err != nil {
		log.Printf("workflow-service: failed to encode impact payload: %v", err)
		return
	}

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("workflow-service: failed to decode impact payload: %v", err)
		return
	}

	if payload.IncidentID == "" {
		log.Printf("workflow-service: impact event missing incidentId")
		return
	}

	if event.CorrelationID == "" {
		log.Printf("workflow-service: impact event missing correlationId")
		return
	}

	impactSnapshot, err := json.Marshal(payload)
	if err != nil {
		log.Printf("workflow-service: failed to create impact snapshot: %v", err)
		return
	}

	workflow, err := c.svc.HandleImpactCalculated(
		context.Background(),
		service.ImpactCalculatedPayload{
			EventID:          event.EventID,
			EventType:        event.EventType,
			IncidentID:       payload.IncidentID,
			CorrelationID:    event.CorrelationID,
			TraceID:          event.TraceID,
			Severity:         payload.Severity,
			AffectedServices: payload.AffectedServices,
			ImpactSnapshot:   impactSnapshot,
		},
	)
	if err != nil {
		log.Printf("workflow-service: failed to create workflow from impact event: %v", err)
		return
	}

	log.Printf("workflow-service: workflow created from impact event: %s", workflow.ID)
}

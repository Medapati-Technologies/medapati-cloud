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

func NewImpactConsumer(
	natsClient *sharednats.Client,
	svc service.WorkflowService,
) *ImpactConsumer {
	return &ImpactConsumer{
		nats: natsClient,
		svc:  svc,
	}
}

func (c *ImpactConsumer) Start() error {
	sub, err := c.nats.Subscribe(
		impactCalculatedSubject,
		c.handleMessage,
	)
	if err != nil {
		return fmt.Errorf(
			"consumer: subscribe to %s: %w",
			impactCalculatedSubject,
			err,
		)
	}

	c.sub = sub

	log.Printf(
		"workflow-service: subscribed to %s",
		impactCalculatedSubject,
	)

	return nil
}

func (c *ImpactConsumer) Stop() error {
	if c.sub != nil {
		return c.sub.Unsubscribe()
	}

	return nil
}

func (c *ImpactConsumer) handleMessage(msg *nats.Msg) {
	var event events.Event

	if err := json.Unmarshal(msg.Data, &event); err != nil {
		log.Printf(
			"workflow-service: failed to unmarshal event envelope: %v",
			err,
		)
		return
	}

	c.handle(event)
}

func (c *ImpactConsumer) handle(e events.Event) {
	var payload impactCalculatedPayload

	payloadBytes, err := json.Marshal(e.Payload)
	if err != nil {
		log.Printf(
			"workflow-service: failed to marshal event payload: %v",
			err,
		)
		return
	}

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf(
			"workflow-service: failed to unmarshal ImpactCalculated payload: %v",
			err,
		)
		return
	}

	correlationID := e.CorrelationID

	if correlationID == "" {
		log.Printf(
			"workflow-service: ImpactCalculated event is missing correlationId",
		)
		return
	}

	impactSnapshot, err := json.Marshal(payload)
	if err != nil {
		log.Printf(
			"workflow-service: failed to marshal impact snapshot: %v",
			err,
		)

		impactSnapshot = json.RawMessage(`{}`)
	}

	ctx := context.Background()

	wf, err := c.svc.HandleImpactCalculated(
		ctx,
		service.ImpactCalculatedPayload{
			IncidentID:       payload.IncidentID,
			CorrelationID:    correlationID,
			TraceID:          e.TraceID,
			Severity:         payload.Severity,
			AffectedServices: payload.AffectedServices,
			ImpactSnapshot:   impactSnapshot,
		},
	)

	if err != nil {
		log.Printf(
			"workflow-service: failed to handle ImpactCalculated for incident %s: %v",
			payload.IncidentID,
			err,
		)
		return
	}

	log.Printf(
		"workflow-service: created and started workflow %s from ImpactCalculated (incident %s)",
		wf.ID,
		payload.IncidentID,
	)
}

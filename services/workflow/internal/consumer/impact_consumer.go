package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"

	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"
)

const ImpactAssessedSubject = "impact.assessed"

type impactPayload struct {
	IncidentID       string   `json:"incidentId"`
	Severity         string   `json:"severity"`
	BlastRadius      int      `json:"blastRadius"`
	AffectedServices []string `json:"affectedServices"`
	ImpactSummary    string   `json:"impactSummary"`
}

// impactEnvelope accepts the canonical camelCase event envelope used by the
// Impact service and the snake_case, flat review payload supplied by the team.
type impactEnvelope struct {
	EventID             string          `json:"eventId"`
	LegacyEventID       string          `json:"event_id"`
	EventType           string          `json:"eventType"`
	LegacyEventType     string          `json:"event_type"`
	TraceID             string          `json:"traceId"`
	LegacyTraceID       string          `json:"trace_id"`
	CorrelationID       string          `json:"correlationId"`
	LegacyCorrelationID string          `json:"correlation_id"`
	Payload             json.RawMessage `json:"payload"`
	impactPayload
}

type ImpactConsumer struct {
	nats *sharednats.Client
	svc  service.WorkflowService
	sub  *nats.Subscription
}

func NewImpactConsumer(natsClient *sharednats.Client, svc service.WorkflowService) *ImpactConsumer {
	return &ImpactConsumer{nats: natsClient, svc: svc}
}

func (c *ImpactConsumer) Start() error {
	if c.nats == nil || c.nats.Conn == nil {
		return fmt.Errorf("consumer: NATS client is nil")
	}

	sub, err := c.nats.Conn.QueueSubscribe(ImpactAssessedSubject, "workflow-service", c.handleMessage)
	if err != nil {
		return fmt.Errorf("consumer: subscribe to %s: %w", ImpactAssessedSubject, err)
	}
	c.sub = sub
	if err := c.nats.Conn.Flush(); err != nil {
		return fmt.Errorf("consumer: flush subscription: %w", err)
	}
	log.Printf("workflow-service: subscribed to %s", ImpactAssessedSubject)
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
	event, payload, err := decodeImpactEvent(msg.Data)
	if err != nil {
		log.Printf("workflow-service: dropping invalid impact event: %v", err)
		return
	}

	snapshot, err := json.Marshal(payload)
	if err != nil {
		log.Printf("workflow-service: encode impact snapshot: %v", err)
		return
	}

	workflow, err := c.svc.HandleImpactAssessed(context.Background(), service.ImpactAssessedPayload{
		EventID:          first(event.EventID, event.LegacyEventID),
		EventType:        first(event.EventType, event.LegacyEventType),
		IncidentID:       payload.IncidentID,
		CorrelationID:    first(event.CorrelationID, event.LegacyCorrelationID),
		TraceID:          first(event.TraceID, event.LegacyTraceID),
		Severity:         payload.Severity,
		BlastRadius:      payload.BlastRadius,
		AffectedServices: payload.AffectedServices,
		ImpactSummary:    payload.ImpactSummary,
		ImpactSnapshot:   snapshot,
	})
	if err != nil {
		log.Printf("workflow-service: process impact event: %v", err)
		return
	}

	log.Printf("workflow-service: processed impact event into workflow %s", workflow.ID)
}

func decodeImpactEvent(data []byte) (impactEnvelope, impactPayload, error) {
	var event impactEnvelope
	if err := json.Unmarshal(data, &event); err != nil {
		return event, impactPayload{}, fmt.Errorf("decode envelope: %w", err)
	}

	eventType := first(event.EventType, event.LegacyEventType)
	if eventType != "ImpactCalculated" && eventType != "ImpactAssessed" {
		return event, impactPayload{}, fmt.Errorf("unexpected event type %q", eventType)
	}

	payload := event.impactPayload
	if len(event.Payload) > 0 && string(event.Payload) != "null" {
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return event, payload, fmt.Errorf("decode payload: %w", err)
		}
	}

	if first(event.EventID, event.LegacyEventID) == "" {
		return event, payload, fmt.Errorf("eventId is required")
	}
	if first(event.TraceID, event.LegacyTraceID) == "" {
		return event, payload, fmt.Errorf("traceId is required")
	}
	if first(event.CorrelationID, event.LegacyCorrelationID) == "" {
		return event, payload, fmt.Errorf("correlationId is required")
	}
	if strings.TrimSpace(payload.IncidentID) == "" {
		return event, payload, fmt.Errorf("incidentId is required")
	}
	if len(payload.AffectedServices) == 0 {
		return event, payload, fmt.Errorf("affectedServices is required")
	}
	return event, payload, nil
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

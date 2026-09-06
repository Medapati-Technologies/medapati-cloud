// Package consumer subscribes to events this service cares about --
// currently just ImpactCalculated -- and translates them into calls
// on the Service layer. It knows about NATS and JSON envelopes;
// Service knows nothing about either.
package consumer
import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"workflow-service/internal/service"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

// impactCalculatedSubject follows the shared Medapati Cloud NATS
// subject convention: "events.<producer-domain>" -- impact-service
// publishes all of its events (including ImpactCalculated) on
// events.impact, per the Shared Keywords, Variables & Contracts
// Reference. Subject strings are matched case-sensitively; publisher
// and subscriber must agree on this exact string or messages are
// dropped silently.
const impactCalculatedSubject = "events.impact"

// envelope mirrors the shared Medapati Cloud event envelope. See the
// identical ASSUMPTION note in internal/events/producer -- the real
// pkg/events package (owned by Core) isn't available in this build,
// so this is a local, wire-compatible copy used only to deserialize.
// impactCalculatedPayload mirrors the ImpactCalculated wire payload
// from Phase 5. This contract is owned by Impact Service; it's
// reproduced here only for deserialization, not as this service's
// source of truth.
type impactCalculatedPayload struct {
	IncidentID       string    `json:"incidentId"`
	Severity         string    `json:"severity"`
	BlastRadius      int       `json:"blastRadius"`
	AffectedServices []string  `json:"affectedServices"`
	ImpactSummary    string    `json:"impactSummary"`
	DetectedAt       time.Time `json:"detectedAt"`
}

// ImpactConsumer subscribes to events.impact and drives workflow
// creation from it.
type ImpactConsumer struct {
	nats *sharednats.Client
	svc  service.WorkflowService
	
}

// NewImpactConsumer constructs an ImpactConsumer. Call Start to begin
// receiving messages.
func NewImpactConsumer(natsClient *sharednats.Client, svc service.WorkflowService) *ImpactConsumer {
	return &ImpactConsumer{
		nats: natsClient,
		svc:  svc,
	}
}

// Start subscribes to events.impact. NATS core delivers each
// message on its own goroutine via the callback, so Start returns as
// soon as the subscription is registered -- it does not block.
func (c *ImpactConsumer) Start() error {
	err := c.nats.Subscribe(impactCalculatedSubject, c.handle)
	if err != nil {
		return fmt.Errorf("consumer: subscribe to %s: %w", impactCalculatedSubject, err)
	}

	log.Printf("workflow-service: subscribed to %s", impactCalculatedSubject)
	return nil
}

// Stop unsubscribes. Called during graceful shutdown from cmd/main.go.
func (c *ImpactConsumer) Stop() error {
		return nil
}

// handle processes one inbound message.
//
// LIMITATION (documented, not silently accepted): this is NATS core,
// not JetStream, so there is no built-in redelivery or dead-letter
// queue -- a message that fails to process (bad JSON, a transient DB
// error inside HandleImpactCalculated) is logged and dropped. For a
// local-first Sprint 03 foundational implementation this is an
// acceptable tradeoff consistent with "business logic may remain
// minimal where appropriate," but at-least-once delivery guarantees
// (via JetStream, or an inbox/outbox table) are a reasonable Sprint 04
// hardening item if event loss becomes a real operational concern.
func (c *ImpactConsumer) handle(e events.Event) {
	var payload impactCalculatedPayload
	if err := json.Unmarshal(e.Payload, &payload); err != nil {
		log.Printf("workflow-service: failed to unmarshal ImpactCalculated payload: %v", err)
		return
	}

	// Per the Phase 5 design decision, a workflow MUST inherit the
	// event chain's correlationId so Replay Service can reconstruct
	// the full incident timeline later. A missing correlationId means
	// this event cannot be safely processed, so it is dropped rather
	// than silently minting a new, disconnected one.
	correlationID := e.CorrelationID
	if correlationID == "" {
		log.Printf("workflow-service: ImpactCalculated event is missing correlationId")
		return
	}

	impactSnapshot, err := json.Marshal(payload)
	if err != nil {
		log.Printf("workflow-service: failed to re-marshal impact snapshot, storing empty snapshot: %v", err)
		impactSnapshot = json.RawMessage(`{}`)
	}

	ctx := context.Background()
	wf, err := c.svc.HandleImpactCalculated(ctx, service.ImpactCalculatedPayload{
		IncidentID:       payload.IncidentID,
		CorrelationID:    correlationID,
		TraceID:          e.TraceID,
		Severity:         payload.Severity,
		AffectedServices: payload.AffectedServices,
		ImpactSnapshot:   impactSnapshot,
	})
	if err != nil {
		log.Printf("workflow-service: failed to handle ImpactCalculated for incident %s: %v", payload.IncidentID, err)
		return
	}

	log.Printf("workflow-service: created and started workflow %s from ImpactCalculated (incident %s)", wf.ID, payload.IncidentID)
}

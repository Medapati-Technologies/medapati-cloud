package events

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

const RecoverySource = "recovery-service"

type Publisher struct {
	nc *nats.Conn
}

func NewPublisher(nc *nats.Conn) *Publisher {
	return &Publisher{nc: nc}
}

// PublishStarted publishes the RecoveryStarted event.
func (p *Publisher) PublishStarted(recovery *models.Recovery) error {
	return p.publish(recovery, sharedevents.EventTypeRecoveryStarted, nil)
}

// PublishCompleted publishes the RecoveryCompleted event together with
// the step statements, so Validation receives them over NATS.
func (p *Publisher) PublishCompleted(
	recovery *models.Recovery,
	steps []*models.RecoveryStep,
) error {
	return p.publish(recovery, sharedevents.EventTypeRecoveryCompleted, steps)
}

// publish builds and publishes a recovery lifecycle event.
func (p *Publisher) publish(
	recovery *models.Recovery,
	eventType string,
	steps []*models.RecoveryStep,
) error {

	if recovery == nil {
		return fmt.Errorf("recovery is required to publish %s", eventType)
	}

	if p == nil || p.nc == nil {
		return fmt.Errorf("NATS connection is required to publish %s", eventType)
	}

	payload := models.RecoveryPayload{
		RecoveryID:    recovery.RecoveryID,
		WorkflowID:    recovery.WorkflowID,
		IncidentID:    recovery.IncidentID,
		TraceID:       recovery.TraceID,
		CorrelationID: recovery.CorrelationID,
		Action:        recovery.Action,
		Target:        recovery.Target,
		Status:        recovery.Status,
		Attempt:       recovery.Attempt,
		Error:         recovery.Error,
		Steps:         steps,
	}

	event, err := sharedevents.New(eventType, RecoverySource, recovery.TraceID, recovery.CorrelationID, payload)
	if err != nil {
		return fmt.Errorf("build %s event: %w", eventType, err)
	}
	subject, registered := sharedevents.SubjectForEventType(eventType)
	if !registered {
		return fmt.Errorf("event type %q is not registered", eventType)
	}
	if err := sharedevents.Validate(event); err != nil {
		return fmt.Errorf("invalid %s event: %w", eventType, err)
	}
	data, err := sharedevents.Encode(event)
	if err != nil {
		return fmt.Errorf("marshal %s event: %w", eventType, err)
	}

	if err := p.nc.Publish(subject, data); err != nil {
		return fmt.Errorf("publish %s to %s: %w", eventType, subject, err)
	}

	// Flush so a broken connection is reported here instead of silently.
	if err := p.nc.FlushTimeout(2 * time.Second); err != nil {
		return fmt.Errorf("flush %s to %s: %w", eventType, subject, err)
	}

	slog.Info(
		"recovery event published",
		"eventType", eventType,
		"subject", subject,
		"recoveryId", recovery.RecoveryID,
	)

	return nil
}

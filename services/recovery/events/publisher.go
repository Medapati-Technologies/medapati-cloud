package events

import (
	"fmt"
	"log/slog"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

const RecoverySource = "recovery-service"

type Publisher struct {
	nc *sharednats.Client
}

func NewPublisher(
	nc *sharednats.Client,
) *Publisher {
	return &Publisher{
		nc: nc,
	}
}

// PublishStarted publishes the RecoveryStarted event.
func (p *Publisher) PublishStarted(
	recovery *models.Recovery,
) error {
	return p.publish(
		recovery,
		sharedevents.EventTypeRecoveryStarted,
	)
}

// PublishCompleted publishes the RecoveryCompleted event.
func (p *Publisher) PublishCompleted(
	recovery *models.Recovery,
) error {
	return p.publish(
		recovery,
		sharedevents.EventTypeRecoveryCompleted,
	)
}

// publish builds and publishes a recovery lifecycle event.
func (p *Publisher) publish(
	recovery *models.Recovery,
	eventType string,
) error {

	if recovery == nil {
		return fmt.Errorf(
			"recovery is required to publish %s",
			eventType,
		)
	}

	if p == nil || p.nc == nil {
		return fmt.Errorf(
			"NATS connection is required to publish %s",
			eventType,
		)
	}

	payload := models.RecoveryPayload{
		RecoveryID:    recovery.RecoveryID,
		WorkflowID:    recovery.WorkflowID,
		IncidentID:    recovery.IncidentID,
		ServiceName:   recovery.ServiceName,
		TraceID:       recovery.TraceID,
		CorrelationID: recovery.CorrelationID,
		Action:        recovery.Action,
		Target:        recovery.Target,
		Status:        recovery.Status,
		Attempt:       recovery.Attempt,
		Error:         recovery.Error,
	}

	event, err := sharedevents.New(
		eventType,
		RecoverySource,
		recovery.TraceID,
		recovery.CorrelationID,
		payload,
	)

	if err != nil {
		return fmt.Errorf(
			"build %s event: %w",
			eventType,
			err,
		)
	}

	// Resolve the subject from the shared event registry.
	// Do not hard-code a NATS subject here.
	subject, registered := sharedevents.SubjectForEventType(
		eventType,
	)

	if !registered {
		return fmt.Errorf(
			"event type %q is not registered in pkg/events",
			eventType,
		)
	}

	if err := p.nc.Publish(subject, event); err != nil {
		return fmt.Errorf(
			"publish %s to %s: %w",
			eventType,
			subject,
			err,
		)
	}

	slog.Info(
		"recovery event published",
		"eventType", eventType,
		"subject", subject,
		"recoveryId", recovery.RecoveryID,
	)

	return nil
}
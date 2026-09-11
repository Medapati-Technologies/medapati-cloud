package events

import (
	"encoding/json"
	"fmt"
	"time"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
	"github.com/nats-io/nats.go"
)

const recoverySubject = "events.recovery"
const recoveryCommandSubject = "events.recovery.command"

type Publisher struct {
	connection *nats.Conn
}

func NewPublisher(connection *nats.Conn) *Publisher {
	return &Publisher{connection: connection}
}

func (p *Publisher) PublishStarted(recovery *models.Recovery) error {
	return p.publish(recovery, "RecoveryStarted")
}

func (p *Publisher) PublishCompleted(recovery *models.Recovery) error {
	return p.publish(recovery, "RecoveryCompleted")
}

func (p *Publisher) PublishRecoveryCommand(workflowID, incidentID, correlationID string) error {
	if p == nil || p.connection == nil {
		return fmt.Errorf("NATS connection is required")
	}
	event := sharedevents.Event{
		EventID:       fmt.Sprintf("recovery-command-%d", time.Now().UnixNano()),
		EventType:     "RecoveryRequested",
		Timestamp:     time.Now().UTC(),
		Source:        "recovery-service",
		CorrelationID: correlationID,
		Payload: map[string]string{
			"action":      "retry_workflow",
			"workflow_id": workflowID,
			"incident_id": incidentID,
		},
	}
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal recovery command: %w", err)
	}
	if err := p.connection.Publish(recoveryCommandSubject, data); err != nil {
		return fmt.Errorf("publish recovery command: %w", err)
	}
	return nil
}

func (p *Publisher) publish(recovery *models.Recovery, eventType string) error {
	event := buildEvent(recovery, eventType)
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal %s event: %w", eventType, err)
	}
	return p.connection.Publish(recoverySubject, data)
}

func buildEvent(recovery *models.Recovery, eventType string) sharedevents.Event {
	correlationID := recovery.CorrelationID
	if correlationID == "" {
		correlationID = recovery.WorkflowID
	}
	return sharedevents.Event{
		EventID:       fmt.Sprintf("recovery-%d", time.Now().UnixNano()),
		EventType:     eventType,
		Timestamp:     time.Now().UTC(),
		Source:        "recovery-service",
		CorrelationID: correlationID,
		Payload: map[string]string{
			"recovery_id": recovery.RecoveryID,
			"workflow_id": recovery.WorkflowID,
			"incident_id": recovery.IncidentID,
			"status":      recovery.Status,
		},
	}
}

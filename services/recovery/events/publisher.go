package events

import (
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func PublishRecoveryStarted(nc *nats.Conn, correlationID, recoveryID, serviceName string) error {
	evt := sharedevents.Event{
		EventID: "evt-" + randomID(), EventType: "RecoveryStarted", Source: "recovery-service",
		CorrelationID: correlationID, Timestamp: time.Now().UTC(),
		Payload: map[string]string{"recoveryId": recoveryID, "service": serviceName},
	}
	data, _ := json.Marshal(evt)
	return nc.Publish("events.recovery", data)
}

func PublishRecoveryCompleted(nc *nats.Conn, correlationID, recoveryID, serviceName, status string) error {
	evt := sharedevents.Event{
		EventID: "evt-" + randomID(), EventType: "RecoveryCompleted", Source: "recovery-service",
		CorrelationID: correlationID, Timestamp: time.Now().UTC(),
		Payload: map[string]string{"recoveryId": recoveryID, "service": serviceName, "status": status},
	}
	data, _ := json.Marshal(evt)
	return nc.Publish("events.recovery", data)
}

func randomID() string {
	b := make([]byte, 4)
	for i := range b {
		b[i] = byte(time.Now().UnixNano() >> uint(i*8))
	}
	return string(rune(b[0]))
}
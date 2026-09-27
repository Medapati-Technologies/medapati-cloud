package main

import (
	"encoding/json"
	"log/slog"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/replay/service"
	"github.com/nats-io/nats.go"
)

func connectNATS(natsURL string) (*nats.Conn, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, err
	}

	slog.Info("connected to NATS")
	return nc, nil
}

// subscribeReplayEvents subscribes to the replay subject and hands every
// decoded event to the Replay Service. It performs no business logic and no
// database access of its own.
func subscribeReplayEvents(nc *nats.Conn, subject string, svc *service.ReplayService) error {
	_, err := nc.Subscribe(subject, func(msg *nats.Msg) {
		var event events.Event

		if err := json.Unmarshal(msg.Data, &event); err != nil {
			slog.Error("failed to decode replay event", "error", err)
			return
		}

		if err := event.Validate(); err != nil {
			slog.Error("invalid replay event", "error", err)
			return
		}

		if err := svc.ProcessEvent(event); err != nil {
			slog.Error("failed to process replay event",
				"error", err,
				"trace_id", event.TraceID,
				"event_id", event.EventID,
			)
			return
		}

		slog.Info(
			"replay event stored",
			"trace_id", event.TraceID,
			"correlation_id", event.CorrelationID,
			"event_id", event.EventID,
			"event_type", event.EventType,
			"source", event.Source,
		)
	})

	if err != nil {
		return err
	}

	slog.Info("subscribed to replay events", "subject", subject)

	return nil
}

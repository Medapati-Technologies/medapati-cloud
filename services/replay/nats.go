package main

import (
	"encoding/json"
    "log/slog"

    "github.com/medapati-cloud/medapati-cloud/pkg/events"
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

func subscribeReplayEvents(nc *nats.Conn, subject string) error {
	_, err := nc.Subscribe(subject, func(msg *nats.Msg) {

		var event events.Event

		if err := json.Unmarshal(msg.Data, &event); err != nil {
			slog.Error("failed to decode replay event", "error", err)
			return
		}

		// Basic validation
		if err := event.Validate(); err != nil {
	        slog.Error("invalid replay event", "error", err)
	        return
        }

		slog.Info(
			"replay event received",
			"trace_id", event.TraceID,
			"event_type", event.EventType,
			"source", event.Source,
		)

		// TODO:
        // Call ReplayService.ProcessEvent(event) once the Service layer
        // implementation is available.
        //
        // The Service layer will:
        // 1. Create a replay session if the Trace ID is new.
        // 2. Append events to an existing replay session.
        // 3. Update replay metadata.
        // 4. Persist the replay session using the Repository layer.

	})

	if err != nil {
		return err
	}

	slog.Info("subscribed to replay events", "subject", subject)

	return nil
}
// Package nats wraps the NATS client so every service publishes and
// subscribes the same way, with the same validation and encoding
// behavior (Shared Package Spec §5). No service should import the raw
// nats.go client library directly — Publish and Subscribe are the only
// sanctioned way to touch NATS (Integration Principles §6.4).
package nats

import (
	"fmt"
	"log/slog"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"

	"github.com/nats-io/nats.go"
)

// Client wraps a *nats.Conn so pkg/nats can centralize validation,
// encoding, and (later) retry/timeout behavior.
type Client struct {
	conn *nats.Conn
}

// Connect opens a connection to the NATS server at url.
func Connect(url string) (*Client, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("nats: connect failed: %w", err)
	}
	slog.Info("connected to NATS", "url", url)
	return &Client{conn: nc}, nil
}

// Publish validates the event, encodes it to JSON, and publishes it to
// the given subject. Validation happens here so malformed events never
// leave the service (fail fast, Integration Principles §6.4).
func (c *Client) Publish(subject string, e events.Event) error {
	if err := events.Validate(e); err != nil {
		return fmt.Errorf("nats: event failed validation: %w", err)
	}

	data, err := events.Encode(e)
	if err != nil {
		return fmt.Errorf("nats: encode failed: %w", err)
	}

	if err := c.conn.Publish(subject, data); err != nil {
		return fmt.Errorf("nats: publish failed: %w", err)
	}

	slog.Info("published event", "subject", subject, "eventType", e.EventType, "correlationId", e.CorrelationID)
	return nil
}

// Subscribe registers a handler for a subject. Incoming messages are
// decoded and validated before the handler ever sees them, so business
// logic always receives a well-formed events.Event.
func (c *Client) Subscribe(subject string, handler func(events.Event)) error {
	_, err := c.conn.Subscribe(subject, func(msg *nats.Msg) {
		e, err := events.Decode(msg.Data)
		if err != nil {
			slog.Error("failed to decode event", "subject", subject, "error", err)
			return
		}
		if err := events.Validate(e); err != nil {
			slog.Error("received invalid event", "subject", subject, "error", err)
			return
		}
		handler(e)
	})
	if err != nil {
		return fmt.Errorf("nats: subscribe failed: %w", err)
	}
	slog.Info("subscribed to subject", "subject", subject)
	return nil
}

func (c *Client) IsConnected() bool {
	return c != nil && c.conn != nil && c.conn.IsConnected()
}

// Close drains and closes the connection. Use in graceful shutdown so
// in-flight messages aren't dropped.
func (c *Client) Close() error {
	return c.conn.Drain()
}

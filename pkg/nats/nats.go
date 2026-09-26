// Package nats wraps the NATS client so every service publishes and
// subscribes the same way, with the same validation and encoding
// behavior (Shared Package Spec §5). No service should import the raw
// nats.go client library directly — Publish and Subscribe are the only
// sanctioned way to touch NATS (Integration Principles §6.4).
package nats

import (
	"fmt"
	"log/slog"
	"time"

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
	var lastErr error
	for attempt := 0; attempt < 30; attempt++ {
		nc, err := nats.Connect(url, nats.Timeout(2*time.Second))
		if err == nil {
			slog.Info("connected to NATS", "url", url)
			return &Client{conn: nc}, nil
		}
		lastErr = err
		slog.Warn("NATS not ready yet; retrying", "url", url, "attempt", attempt+1, "error", err)
		time.Sleep(500 * time.Millisecond)
	}
	return nil, fmt.Errorf("nats: connect failed: %w", lastErr)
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
	if err := c.conn.Flush(); err != nil {
		return fmt.Errorf("nats: flush publish failed: %w", err)
	}

	slog.Info("published event", "subject", subject, "eventType", e.EventType, "correlationId", e.CorrelationID)
	return nil
}

// Subscribe registers a handler for a subject. Incoming messages are
// decoded and validated before the handler ever sees them, so business
// logic always receives a well-formed events.Event.
func (c *Client) Subscribe(subject string, handler func(events.Event)) error {
	_, err := c.conn.Subscribe(subject, func(msg *nats.Msg) {
		sample := string(msg.Data)
		if len(sample) > 160 {
			sample = sample[:160]
		}
		slog.Info("received NATS message", "subject", msg.Subject, "bytes", len(msg.Data), "sample", sample)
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
	if err := c.conn.Flush(); err != nil {
		return fmt.Errorf("nats: flush subscription failed: %w", err)
	}
	slog.Info("subscribed to subject", "subject", subject)
	return nil
}

// Flush waits for the server to acknowledge the pending subscription
// before the caller proceeds.
func (c *Client) Flush() error {
	if c == nil || c.conn == nil {
		return fmt.Errorf("nats: client is nil")
	}
	if err := c.conn.Flush(); err != nil {
		return fmt.Errorf("nats: flush failed: %w", err)
	}
	return nil
}

// Close drains and closes the connection. Use in graceful shutdown so
// in-flight messages aren't dropped.
func (c *Client) Close() error {
	return c.conn.Drain()
}

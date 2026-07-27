// Package events defines the single shared Event struct used by every
// Medapati Cloud service to publish and subscribe to NATS.
//
// Per the Shared Keywords, Variables & Contracts Reference:
//   - Never define a service-local event struct — always import this one.
//   - Never rename these fields.
//   - Never add extra fields to this struct — put extra data in Payload.
package events

import "time"

type Event struct {
	EventID       string
	EventType     string
	Source        string
	CorrelationID string
	Timestamp     time.Time
	Payload       interface{}
}

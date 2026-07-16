package models

import "time"

type CorrelationEvent struct {
	EventID       string      `json:"eventId"`
	EventType     string      `json:"eventType"`
	CorrelationID string      `json:"correlationId"`
	Timestamp     time.Time   `json:"timestamp"`
	Source        string      `json:"source"`
	Payload       interface{} `json:"payload"`
}

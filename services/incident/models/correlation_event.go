package models

import "time"

type CorrelationEvent struct {
	EventID       string
	EventType     string
	CorrelationID string
	Timestamp     time.Time
	Source        string
	Payload       interface{}
}

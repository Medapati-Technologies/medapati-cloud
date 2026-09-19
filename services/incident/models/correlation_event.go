package models

import "time"

type CorrelationEvent struct {
	EventID       string      `json:"eventId" gorm:"column:event_id"`
	EventType     string      `json:"eventType" gorm:"column:event_type"`
	TraceID       string      `json:"traceId" gorm:"column:trace_id"`
	CorrelationID string      `json:"correlationId,omitempty" gorm:"column:correlation_id"`
	Timestamp     time.Time   `json:"timestamp" gorm:"column:timestamp"`
	Source        string      `json:"source" gorm:"column:source"`
	Payload       interface{} `json:"payload" gorm:"type:jsonb"`
}

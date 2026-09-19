package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type IncidentState string

const (
	StateOpen          IncidentState = "OPEN"
	StateInvestigating IncidentState = "INVESTIGATING"
	StateRecovering    IncidentState = "RECOVERING"
	StateResolved      IncidentState = "RESOLVED"
)

// CorrelationEventWithJSON handles JSONB marshaling/unmarshaling for PostgreSQL
type CorrelationEventWithJSON struct {
	EventID       string      `json:"eventId"`
	EventType     string      `json:"eventType"`
	TraceID       string      `json:"traceId"`
	CorrelationID string      `json:"correlationId,omitempty"`
	Timestamp     time.Time   `json:"timestamp"`
	Source        string      `json:"source"`
	Payload       interface{} `json:"payload"`
}

// Value implements driver.Valuer interface for JSONB
func (c CorrelationEventWithJSON) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan implements sql.Scanner interface for JSONB
func (c *CorrelationEventWithJSON) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, c)
}

type Incident struct {
	IncidentID       string                   `json:"incidentId" gorm:"primaryKey"`
	TraceID          string                   `json:"traceId"`
	CorrelationID    string                   `json:"correlationId,omitempty"`
	State            IncidentState            `json:"state" gorm:"type:varchar"`
	CreatedAt        time.Time                `json:"createdAt"`
	CorrelationEvent CorrelationEventWithJSON `json:"correlationEvent" gorm:"type:jsonb"`
	Evidence         []EvidenceItem           `json:"evidence" gorm:"foreignKey:IncidentID;references:IncidentID"`
}

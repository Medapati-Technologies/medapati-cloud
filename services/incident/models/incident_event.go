package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// JSONMap is a custom type to handle JSONB safely in GORM
type JSONMap map[string]interface{}

// Scan implements the sql.Scanner interface (Reads from DB)
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, j)
}

// Value implements the driver.Valuer interface (Writes to DB)
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

type IncidentState string

const (
	StateOpen          IncidentState = "OPEN"
	StateInvestigating IncidentState = "INVESTIGATING"
	StateRecovering    IncidentState = "RECOVERING"
	StateResolved      IncidentState = "RESOLVED"
)

type Incident struct {
	IncidentID    string        `gorm:"primaryKey" json:"incidentId"`
	TraceID       string        `json:"traceId"`
	CorrelationID string        `json:"correlationId"`
	State         IncidentState `json:"state"`
	CreatedAt     time.Time     `json:"createdAt"`

	// Use the bulletproof custom JSONMap type
	CorrelationEvent JSONMap `gorm:"type:jsonb" json:"correlationEvent"`
}

// CorrelationEvent is used for parsing the incoming NATS message from the Correlation Service
// Uses snake_case to match the Correlation Service's format
type CorrelationEvent struct {
	EventID       string                 `json:"event_id"`       // ✅ snake_case
	EventType     string                 `json:"event_type"`     // ✅ snake_case
	TraceID       string                 `json:"trace_id"`       // ✅ snake_case
	CorrelationID string                 `json:"correlation_id"` // ✅ snake_case
	Timestamp     time.Time              `json:"timestamp"`
	Source        string                 `json:"source"`
	Payload       map[string]interface{} `json:"payload"`
}

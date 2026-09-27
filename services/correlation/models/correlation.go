package models

import "time"

type Correlation struct {
	CorrelationID string `json:"correlation_id"`
	TraceID       string `json:"trace_id"`

	Service  string `json:"service"`
	Category string `json:"category"`

	DetectionIDs []string `json:"detection_ids"`
	RuleName     string   `json:"rule_name"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

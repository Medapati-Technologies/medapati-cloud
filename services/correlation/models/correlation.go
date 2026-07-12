package models

import "time"

type Correlation struct {
	CorrelationID string    `json:"correlation_id"`
	TraceID       string    `json:"trace_id"`
	DetectionIDs  []string  `json:"detection_ids"`
	RuleName      string    `json:"rule_name"`
	Service       string    `json:"service"`
	Category      string    `json:"category"`
	Severity      string    `json:"severity"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
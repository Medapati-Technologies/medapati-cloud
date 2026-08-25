package models

import "time"

// EvidenceType defines the kind of evidence attached to an incident
type EvidenceType string

const (
	EvidenceLog       EvidenceType = "LOG"
	EvidenceMetric    EvidenceType = "METRIC"
	EvidenceTrace     EvidenceType = "TRACE"
	EvidenceDetection EvidenceType = "DETECTION"
)

// EvidenceItem represents a single piece of evidence (a log snippet, metric, etc.)
type EvidenceItem struct {
	ID        string       `json:"evidenceId"`
	Type      EvidenceType `json:"type"`   // LOG, METRIC, TRACE, or DETECTION
	Source    string       `json:"source"` // e.g., "telemetry-service"
	Timestamp time.Time    `json:"timestamp"`
	Content   interface{}  `json:"content"` // Flexible JSON for the actual log/metric data
}

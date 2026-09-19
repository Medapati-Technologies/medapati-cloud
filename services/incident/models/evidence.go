package models

import "time"

// EvidenceItem represents detection metric data stored for incident investigation
type EvidenceItem struct {
	ID          string                 `json:"evidenceId" gorm:"primaryKey"`
	IncidentID  string                 `json:"incidentId" gorm:"index"`
	DetectionID string                 `json:"detectionId"`
	Source      string                 `json:"source"`
	Timestamp   time.Time              `json:"timestamp"`
	MetricData  map[string]interface{} `json:"metricData" gorm:"type:jsonb"`
}

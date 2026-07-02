package models

import "time"

const (
	StatusOpen          = "open"
	StatusInvestigating = "investigating"
	StatusRecovering    = "recovering"
	StatusResolved      = "resolved"
)

const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"
)

type Incident struct {
	ID          string
	Severity    string
	Status      string
	Source      string
	Title       string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
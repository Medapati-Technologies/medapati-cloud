package models

import "time"

<<<<<<< HEAD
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
=======
type Incident struct {
	ID          string    `json:"id"`
	Severity    string    `json:"severity"`
	Status      string    `json:"status"`
	Source      string    `json:"source"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
>>>>>>> Service/Impact-sprint05

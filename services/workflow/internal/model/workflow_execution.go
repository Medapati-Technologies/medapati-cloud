package model

import (
	"time"

	"github.com/google/uuid"
)

// WorkflowExecution represents a workflow execution record.
type WorkflowExecution struct {
	ExecutionID uuid.UUID
	WorkflowID  string
	AnalysisID  uuid.UUID

	State       string
	PreviousState string

	StartedAt   *time.Time
	CompletedAt *time.Time

	CreatedAt   time.Time
	UpdatedAt   time.Time
}

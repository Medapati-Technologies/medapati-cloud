package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WorkflowBlueprint represents a reusable recovery workflow template.
type WorkflowBlueprint struct {
	BlueprintID       uuid.UUID
	AnalysisID        uuid.UUID
	RecoveryStrategy  string
	ValidationCriteria json.RawMessage
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

package model

import "time"

// ResolutionReport contains the complete resolution details for a workflow.
type ResolutionReport struct {
	EventID             string         `json:"eventId"`
	EventType           string         `json:"eventType"`
	TraceID             string         `json:"traceId"`
	IncidentID          string         `json:"incidentId"`
	CorrelationID       string         `json:"correlationId"`
	WorkflowName        string         `json:"workflowName"`
	Status              WorkflowStatus `json:"status"`
	TriggerSource       string         `json:"triggerSource"`
	ImpactDetails       interface{}    `json:"impactDetails"`
	RecommendedResponse string         `json:"recommendedResponse"`
	PlanOfAction        []POAStep      `json:"planOfAction"`
	ExpectedOutcome     string         `json:"expectedOutcome"`
	ResolutionPlan      []ReportStep   `json:"resolutionPlan,omitempty"`
	Summary             string         `json:"summary"`
	StartedAt           *time.Time     `json:"startedAt,omitempty"`
	CompletedAt         *time.Time     `json:"completedAt,omitempty"`
}

// POAStep represents one step in the resolution Plan of Action.
type POAStep struct {
	StepOrder      int         `json:"stepOrder"`
	Action         string      `json:"action"`
	Description    string      `json:"description"`
	Target         interface{} `json:"target"`
	Reason         string      `json:"reason"`
	ExpectedResult string      `json:"expectedResult"`
	Status         StepStatus  `json:"status"`
}

// ReportStep represents an execution step in the resolution report.
type ReportStep struct {
	StepOrder      int         `json:"stepOrder"`
	Action         string      `json:"action"`
	Description    string      `json:"description"`
	Target         interface{} `json:"target"`
	Reason         string      `json:"reason"`
	ExpectedResult string      `json:"expectedResult"`
	Status         StepStatus  `json:"status"`
}

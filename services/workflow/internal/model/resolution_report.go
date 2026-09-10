package model

import "time"

type ResolutionReport struct {
	WorkflowID          string         `json:"workflowId"`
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

type POAStep struct {
	StepOrder      int         `json:"stepOrder"`
	Action         string      `json:"action"`
	Description    string      `json:"description"`
	Target         interface{} `json:"target"`
	Reason         string      `json:"reason"`
	ExpectedResult string      `json:"expectedResult"`
	Status         StepStatus  `json:"status"`
}

type ReportStep struct {
	StepOrder  int         `json:"stepOrder"`
	ActionType string      `json:"actionType"`
	Status     StepStatus  `json:"status"`
	Input      interface{} `json:"input"`
	Output     interface{} `json:"output"`
}

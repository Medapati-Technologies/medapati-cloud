package service

import "strings"

var blueprints = []WorkflowBlueprint{
	{
		ID:          "WF001",
		Name:        "Failover",
		Severity:    "critical",
		ServiceType: "database",
	},
	{
		ID:          "WF002",
		Name:        "Restart Service",
		Severity:    "high",
		ServiceType: "api",
	},
	{
		ID:          "WF003",
		Name:        "Notify Team",
		Severity:    "medium",
		ServiceType: "application",
	},
	{
		ID:          "WF004",
		Name:        "Monitor",
		Severity:    "low",
		ServiceType: "general",
	},
}

// SelectWorkflow selects a workflow based on severity and service type.
func SelectWorkflow(severity string, serviceType string) string {
	severity = strings.ToLower(strings.TrimSpace(severity))
	serviceType = strings.ToLower(strings.TrimSpace(serviceType))

	for _, workflow := range blueprints {
		if workflow.Severity == severity &&
			workflow.ServiceType == serviceType {
			return workflow.Name
		}
	}

	return "Unknown Workflow"
}

// ListWorkflowDefinitions returns all available workflow definitions.
func ListWorkflowDefinitions() []WorkflowBlueprint {
	return blueprints
}

// GetWorkflowDefinition returns a workflow definition by ID.
func GetWorkflowDefinition(id string) (WorkflowBlueprint, bool) {
	id = strings.TrimSpace(id)

	for _, workflow := range blueprints {
		if workflow.ID == id {
			return workflow, true
		}
	}

	return WorkflowBlueprint{}, false
}

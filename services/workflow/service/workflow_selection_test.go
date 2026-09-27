package service

import "testing"

func TestSelectWorkflow(t *testing.T) {
	tests := []struct {
		name        string
		severity    string
		serviceType string
		expected    string
	}{
		{
			name:        "critical database",
			severity:    "critical",
			serviceType: "database",
			expected:    "Failover",
		},
		{
			name:        "high api",
			severity:    "high",
			serviceType: "api",
			expected:    "Restart Service",
		},
		{
			name:        "medium application",
			severity:    "medium",
			serviceType: "application",
			expected:    "Notify Team",
		},
		{
			name:        "low general",
			severity:    "low",
			serviceType: "general",
			expected:    "Monitor",
		},
		{
			name:        "unknown combination",
			severity:    "critical",
			serviceType: "api",
			expected:    "Unknown Workflow",
		},
		{
			name:        "case insensitive",
			severity:    "CRITICAL",
			serviceType: "DATABASE",
			expected:    "Failover",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SelectWorkflow(tt.severity, tt.serviceType)

			if result != tt.expected {
				t.Errorf(
					"SelectWorkflow(%q, %q) = %q, want %q",
					tt.severity,
					tt.serviceType,
					result,
					tt.expected,
				)
			}
		})
	}
}

func TestListWorkflowDefinitions(t *testing.T) {
	workflows := ListWorkflowDefinitions()

	if len(workflows) != 4 {
		t.Fatalf(
			"ListWorkflowDefinitions() returned %d workflows, want 4",
			len(workflows),
		)
	}
}

func TestGetWorkflowDefinition(t *testing.T) {
	workflow, found := GetWorkflowDefinition("WF001")

	if !found {
		t.Fatal("expected WF001 to be found")
	}

	if workflow.Name != "Failover" {
		t.Errorf(
			"workflow name = %q, want %q",
			workflow.Name,
			"Failover",
		)
	}

	if workflow.Severity != "critical" {
		t.Errorf(
			"workflow severity = %q, want %q",
			workflow.Severity,
			"critical",
		)
	}

	if workflow.ServiceType != "database" {
		t.Errorf(
			"workflow service type = %q, want %q",
			workflow.ServiceType,
			"database",
		)
	}
}

func TestGetWorkflowDefinitionNotFound(t *testing.T) {
	_, found := GetWorkflowDefinition("WF999")

	if found {
		t.Fatal("expected WF999 not to be found")
	}
}

package service

import (
	"fmt"
	"strings"
)

const (
	StatusPending   = "pending"
	StatusRunning   = "running"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
)

type WorkflowExecution struct {
	ID       string `json:"id"`
	Workflow string `json:"workflow"`
	Status   string `json:"status"`
	Message  string `json:"message"`
}

var executions = []WorkflowExecution{}

func ExecuteWorkflow(workflowName string) WorkflowExecution {
	workflowName = strings.TrimSpace(workflowName)

	if workflowName == "" {
		return WorkflowExecution{
			Status:  StatusFailed,
			Message: "workflow name is required",
		}
	}

	execution := WorkflowExecution{
		ID:       fmt.Sprintf("EXEC-%03d", len(executions)+1),
		Workflow: workflowName,
		Status:   StatusPending,
		Message:  "workflow execution pending",
	}

	executions = append(executions, execution)

	// Start execution
	executions[len(executions)-1].Status = StatusRunning
	executions[len(executions)-1].Message = "workflow execution in progress"

	// Workflow execution logic
	// TODO: actual workflow steps will be executed here

	executions[len(executions)-1].Status = StatusCompleted
	executions[len(executions)-1].Message = "workflow executed successfully"

	return executions[len(executions)-1]
}

func GetWorkflowExecution(id string) (WorkflowExecution, bool) {
	for _, execution := range executions {
		if execution.ID == id {
			return execution, true
		}
	}

	return WorkflowExecution{}, false
}

func ListWorkflowExecutions() []WorkflowExecution {
	return executions
}

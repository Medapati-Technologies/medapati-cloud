package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/service"
)

type WorkflowRequest struct {
	Severity    string `json:"severity"`
	ServiceType string `json:"serviceType"`
}

type WorkflowResponse struct {
	SelectedWorkflow string `json:"selectedWorkflow"`
}

// CreateWorkflow selects a workflow based on severity and service type.
func CreateWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req WorkflowRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Severity) == "" ||
		strings.TrimSpace(req.ServiceType) == "" {
		http.Error(
			w,
			"severity and serviceType are required",
			http.StatusBadRequest,
		)
		return
	}

	selected := service.SelectWorkflow(req.Severity, req.ServiceType)

	response := WorkflowResponse{
		SelectedWorkflow: selected,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetWorkflow returns a sample workflow.
func GetWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := WorkflowResponse{
		SelectedWorkflow: "Sample Workflow",
	}

	json.NewEncoder(w).Encode(response)
}

// ListWorkflows returns all workflow definitions.
func ListWorkflows(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	workflows := service.ListWorkflowDefinitions()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(workflows)
}

// ExecuteWorkflow executes a workflow.
func ExecuteWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Workflow string `json:"workflow"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Workflow) == "" {
		http.Error(w, "workflow is required", http.StatusBadRequest)
		return
	}

	execution := service.ExecuteWorkflow(req.Workflow)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(execution)
}

// GetWorkflowExecution returns one workflow execution by ID.
func GetWorkflowExecution(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/workflow-executions/")

	if strings.TrimSpace(id) == "" {
		http.Error(w, "execution ID is required", http.StatusBadRequest)
		return
	}

	execution, found := service.GetWorkflowExecution(id)

	if !found {
		http.Error(w, "Execution not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(execution)
}

// ListWorkflowExecutions returns all workflow executions.
func ListWorkflowExecutions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	executions := service.ListWorkflowExecutions()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(executions)
}

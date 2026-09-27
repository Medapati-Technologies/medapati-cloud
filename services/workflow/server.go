package main

import (
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/handlers"
)

func registerRoutes() {
	http.HandleFunc("/health", handlers.HealthHandler)

	// Workflow selection and definition management.
	http.HandleFunc("/workflows", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.CreateWorkflow(w, r)
		case http.MethodGet:
			handlers.ListWorkflows(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/workflows/", handlers.GetWorkflow)

	// Workflow execution.
	http.HandleFunc("/workflow-executions", handlers.ExecuteWorkflow)

	// Workflow execution tracking.
	http.HandleFunc("/workflow-executions/", handlers.GetWorkflowExecution)
	http.HandleFunc("/workflow-tracking", handlers.ListWorkflowExecutions)
}

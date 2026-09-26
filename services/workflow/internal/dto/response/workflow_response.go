// Package response defines the shapes of data the Workflow Service
// returns over HTTP, and the mapper functions that build them from
// internal/model types. Controllers call these mappers rather than
// serializing model.Workflow directly, so internal fields never leak
// across the API boundary by accident.
package response

import (
	"encoding/json"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
)

// WorkflowStepResponse is the public shape of a workflow step.
type WorkflowStepResponse struct {
	ID          string          `json:"id"`
	StepOrder   int             `json:"stepOrder"`
	ActionType  string          `json:"actionType"`
	Status      string          `json:"status"`
	Input       json.RawMessage `json:"input"`
	Output      json.RawMessage `json:"output"`
	StartedAt   *time.Time      `json:"startedAt"`
	CompletedAt *time.Time      `json:"completedAt"`
}

// WorkflowResponse is the full detail shape, returned by Create, Get,
// Update, Execute, Pause, Resume, and Cancel.
type WorkflowResponse struct {
	ID             string                  `json:"id"`
	IncidentID     string                  `json:"incidentId"`
	CorrelationID  string                  `json:"correlationId"`
	Name           string                  `json:"name"`
	Status         string                  `json:"status"`
	TriggerSource  string                  `json:"triggerSource"`
	ImpactSnapshot json.RawMessage         `json:"impactSnapshot"`
	Steps          []WorkflowStepResponse  `json:"steps"`
	CreatedAt      time.Time               `json:"createdAt"`
	StartedAt      *time.Time              `json:"startedAt"`
	CompletedAt    *time.Time              `json:"completedAt"`
	UpdatedAt      time.Time               `json:"updatedAt"`
}

// WorkflowSummaryResponse is the lightweight shape used in list
// results -- no nested steps, keeping list payloads small. Callers
// that need step detail should follow up with Get.
type WorkflowSummaryResponse struct {
	ID         string    `json:"id"`
	IncidentID string    `json:"incidentId"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
}

// PaginationMeta describes the current page of a list result.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

// WorkflowListResponse is the body of GET /api/v1/workflows.
type WorkflowListResponse struct {
	Data       []WorkflowSummaryResponse `json:"data"`
	Pagination PaginationMeta            `json:"pagination"`
}

// ErrorDetail is the inner payload of every error response, shared
// across all Medapati Cloud services per the platform-wide error
// envelope convention.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// ErrorResponse is the body of every non-2xx response.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// NewErrorResponse is a small convenience constructor used by
// controllers and middleware so the envelope shape can't drift.
func NewErrorResponse(code, message string) ErrorResponse {
	return ErrorResponse{Error: ErrorDetail{Code: code, Message: message}}
}

// FromModel builds the full detail response from a domain Workflow.
func FromModel(w *model.Workflow) WorkflowResponse {
	steps := make([]WorkflowStepResponse, 0, len(w.Steps))
	for i := range w.Steps {
		steps = append(steps, FromModelStep(&w.Steps[i]))
	}
	return WorkflowResponse{
		ID:             w.ID,
		IncidentID:     w.IncidentID,
		CorrelationID:  w.CorrelationID,
		Name:           w.Name,
		Status:         string(w.Status),
		TriggerSource:  w.TriggerSource,
		ImpactSnapshot: w.ImpactSnapshot,
		Steps:          steps,
		CreatedAt:      w.CreatedAt,
		StartedAt:      w.StartedAt,
		CompletedAt:    w.CompletedAt,
		UpdatedAt:      w.UpdatedAt,
	}
}

// FromModelStep builds the public shape of a single step.
func FromModelStep(s *model.WorkflowStep) WorkflowStepResponse {
	return WorkflowStepResponse{
		ID:          s.ID.String(),
		StepOrder:   s.StepOrder,
		ActionType:  s.ActionType,
		Status:      string(s.Status),
		Input:       s.Input,
		Output:      s.Output,
		StartedAt:   s.StartedAt,
		CompletedAt: s.CompletedAt,
	}
}

// FromModelSummary builds the lightweight list-item shape.
func FromModelSummary(w *model.Workflow) WorkflowSummaryResponse {
	return WorkflowSummaryResponse{
		ID:         w.ID,
		IncidentID: w.IncidentID,
		Name:       w.Name,
		Status:     string(w.Status),
		CreatedAt:  w.CreatedAt,
	}
}

// NewPaginationMeta computes total pages from item count and page size.
func NewPaginationMeta(page, pageSize, totalItems int) PaginationMeta {
	totalPages := totalItems / pageSize
	if totalItems%pageSize != 0 {
		totalPages++
	}
	if totalPages == 0 {
		totalPages = 1
	}
	return PaginationMeta{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}
}

package controller

import (
	"net/http"
	"strconv"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/request"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/response"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/repository"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"
)

// WorkflowController wires HTTP requests to the WorkflowService. It
// holds no state beyond the service dependency, and contains no
// business rules -- every decision (validity, transitions, errors) is
// made by Service or Model.
type WorkflowController struct {
	svc service.WorkflowService
}

// NewWorkflowController constructs a WorkflowController.
func NewWorkflowController(svc service.WorkflowService) *WorkflowController {
	return &WorkflowController{svc: svc}
}

// Create handles POST /api/v1/workflows.
func (c *WorkflowController) Create(w http.ResponseWriter, r *http.Request) {
	var req request.CreateWorkflowRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "request body must be valid JSON")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	wf, err := c.svc.CreateWorkflow(r.Context(), &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, response.FromModel(wf))
}

// Get handles GET /api/v1/workflows/{id}.
func (c *WorkflowController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}

	wf, err := c.svc.GetWorkflow(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response.FromModel(wf))
}

// Update handles PUT /api/v1/workflows/{id}.
func (c *WorkflowController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}

	var req request.UpdateWorkflowRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "request body must be valid JSON")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	wf, err := c.svc.UpdateWorkflow(r.Context(), id, &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response.FromModel(wf))
}

// Delete handles DELETE /api/v1/workflows/{id}.
func (c *WorkflowController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}

	if err := c.svc.DeleteWorkflow(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Execute handles POST /api/v1/workflows/{id}/execute.
func (c *WorkflowController) Execute(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}

	wf, err := c.svc.ExecuteWorkflow(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response.FromModel(wf))
}

// Pause handles POST /api/v1/workflows/{id}/pause.
func (c *WorkflowController) Pause(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}

	wf, err := c.svc.PauseWorkflow(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response.FromModel(wf))
}

// Resume handles POST /api/v1/workflows/{id}/resume.
func (c *WorkflowController) Resume(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}

	wf, err := c.svc.ResumeWorkflow(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response.FromModel(wf))
}

// Cancel handles POST /api/v1/workflows/{id}/cancel. The request body
// is optional -- an absent or empty body simply means no reason was
// given.
func (c *WorkflowController) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}

	var req request.CancelWorkflowRequest
	if err := decodeOptionalJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "request body must be valid JSON")
		return
	}

	wf, err := c.svc.CancelWorkflow(r.Context(), id, req.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response.FromModel(wf))
}

// List handles GET /api/v1/workflows?status=&incidentId=&page=&pageSize=.
func (c *WorkflowController) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	q := request.ListWorkflowsQuery{
		Status:     query.Get("status"),
		IncidentID: query.Get("incidentId"),
		Page:       parseIntOrDefault(query.Get("page"), 1),
		PageSize:   parseIntOrDefault(query.Get("pageSize"), 20),
	}
	if err := q.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_QUERY_PARAM", err.Error())
		return
	}

	filter := repository.ListFilter{
		Status:   q.Status,
		Page:     q.Page,
		PageSize: q.PageSize,
	}
	if q.IncidentID != "" {
		// incidentId is a shared, cross-service ID string in the
		// "inc-" format (Shared Keywords, Variables & Contracts
		// Reference, section 9), not a bare UUID -- used as-is.
		incidentID := q.IncidentID
		filter.IncidentID = &incidentID
	}

	workflows, totalItems, err := c.svc.ListWorkflows(r.Context(), filter)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	summaries := make([]response.WorkflowSummaryResponse, 0, len(workflows))
	for _, wf := range workflows {
		summaries = append(summaries, response.FromModelSummary(wf))
	}

	writeJSON(w, http.StatusOK, response.WorkflowListResponse{
		Data:       summaries,
		Pagination: response.NewPaginationMeta(q.Page, q.PageSize, totalItems),
	})
}

// -- small local parsing helpers, kept out of http_util.go since
// they're only used by List --------------------------------------------

func parseIntOrDefault(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

// Report handles GET /api/v1/workflows/{id}/report.
func (c *WorkflowController) Report(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}

	report, err := c.svc.GenerateResolutionReport(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, report)
}

package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

// apiResponse is the JSON envelope used by the recovery endpoints.
type apiResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// respondJSON writes {"success":true,"message":...,"data":...}.
func respondJSON(w http.ResponseWriter, code int, message string, data any) {
	respondRaw(w, code, apiResponse{Success: true, Message: message, Data: data})
}

// respondError writes {"success":false,"message":...,"data":null}.
func respondError(w http.ResponseWriter, code int, message string) {
	respondRaw(w, code, apiResponse{Success: false, Message: message})
}

// respondRaw writes v as JSON with no envelope.
func respondRaw(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

type RecoveryService interface {
	StartRecovery(plan services.RecoveryPlan) (*models.Recovery, error)
	GetRecovery(id string) (*models.Recovery, error)
	ListRecoveries() ([]*models.Recovery, error)
	GetSteps(recoveryID string) ([]*models.RecoveryStep, error)
	GetStatements(recoveryID string) (*models.RecoveryStatements, error)
	LatestRecoveryID() (string, error)
}

type StartRecoveryRequest struct {
	WorkflowID    string `json:"workflowId"`
	IncidentID    string `json:"incidentId"`
	TraceID       string `json:"traceId"`
	CorrelationID string `json:"correlationId,omitempty"`

	Action string `json:"action"`
	Target string `json:"target"`

	// Steps is optional: the ordered step messages, if the caller wants
	// to supply the workflow's step order manually.
	Steps []string `json:"steps,omitempty"`
}

type RecoveryHandler struct {
	service RecoveryService
}

func NewRecoveryHandler(service RecoveryService) *RecoveryHandler {
	return &RecoveryHandler{service: service}
}

func (h *RecoveryHandler) Start(w http.ResponseWriter, r *http.Request) {

	if h == nil || h.service == nil {
		respondError(w, http.StatusInternalServerError, "recovery service is unavailable")
		return
	}

	defer r.Body.Close()

	var request StartRecoveryRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	recovery, err := h.service.StartRecovery(
		services.RecoveryPlan{
			WorkflowID:    strings.TrimSpace(request.WorkflowID),
			IncidentID:    strings.TrimSpace(request.IncidentID),
			TraceID:       strings.TrimSpace(request.TraceID),
			CorrelationID: strings.TrimSpace(request.CorrelationID),
			Action:        strings.TrimSpace(request.Action),
			Target:        strings.TrimSpace(request.Target),
			Steps:         request.Steps,
		},
	)

	if err != nil {
		writeServiceError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, "recovery completed", recovery)
}

func (h *RecoveryHandler) Get(w http.ResponseWriter, r *http.Request) {

	if h == nil || h.service == nil {
		respondError(w, http.StatusInternalServerError, "recovery service is unavailable")
		return
	}

	recovery, err := h.service.GetRecovery(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, "recovery found", recovery)
}

func (h *RecoveryHandler) List(w http.ResponseWriter, r *http.Request) {

	if h == nil || h.service == nil {
		respondError(w, http.StatusInternalServerError, "recovery service is unavailable")
		return
	}

	recoveries, err := h.service.ListRecoveries()
	if err != nil {
		writeServiceError(w, err)
		return
	}

	if recoveries == nil {
		recoveries = []*models.Recovery{}
	}

	respondJSON(w, http.StatusOK, "recoveries listed", recoveries)
}

// Statements implements GET /recoveries/{id}/statements: the JSON
// document confirming which workflow steps were executed.
func (h *RecoveryHandler) Statements(w http.ResponseWriter, r *http.Request) {

	if h == nil || h.service == nil {
		respondError(w, http.StatusInternalServerError, "recovery service is unavailable")
		return
	}

	document, err := h.service.GetStatements(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, "recovery statements found", document)
}

// stepStatusResponse is one entry of the "steps" array.
type stepStatusResponse struct {
	Step    int    `json:"step"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// recoveryStatusResponse is the exact response shape of
// GET /api/recovery/status, as specified for the frontend.
type recoveryStatusResponse struct {
	Status      string               `json:"status"`
	CurrentStep int                  `json:"current_step"`
	Steps       []stepStatusResponse `json:"steps"`
}

// Status implements GET /api/recovery/status.
//
// The frontend polls this to see which recovery step has been reached.
// Pass ?recoveryId=... for a specific recovery; when omitted, the most
// recently started recovery is reported. The response shape is fixed by
// the frontend spec (snake_case), so it is written directly rather than
// through the shared JSON envelope.
func (h *RecoveryHandler) Status(w http.ResponseWriter, r *http.Request) {

	if h == nil || h.service == nil {
		respondError(w, http.StatusInternalServerError, "recovery service is unavailable")
		return
	}

	recoveryID := strings.TrimSpace(r.URL.Query().Get("recoveryId"))

	if recoveryID == "" {
		latest, err := h.service.LatestRecoveryID()
		if err != nil {
			writeServiceError(w, err)
			return
		}
		recoveryID = latest
	}

	steps, err := h.service.GetSteps(recoveryID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	response := buildRecoveryStatusResponse(steps)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// buildRecoveryStatusResponse converts the stored steps into the
// frontend response.
//
//   - steps lists every step that has started (completed / in_progress /
//     failed); steps that have not started yet are not listed
//   - message is the step text stored for the step (e.g.
//     "Payment service recovered successfully")
//   - current_step is the last step that has completed
//   - status is "in_progress" while running, "recovery_completed" once
//     every step has completed, "recovery_failed" if a step failed
func buildRecoveryStatusResponse(steps []*models.RecoveryStep) recoveryStatusResponse {

	response := recoveryStatusResponse{
		Status: "in_progress",
		Steps:  make([]stepStatusResponse, 0, len(steps)),
	}

	// Evaluated over ALL steps, including ones that have not started,
	// so a recovery is never reported complete while steps remain.
	allCompleted := len(steps) > 0
	anyFailed := false

	for _, step := range steps {

		if step.Status != models.StepStatusPending {
			response.Steps = append(response.Steps, stepStatusResponse{
				Step:    step.StepNumber,
				Status:  step.Status,
				Message: step.Description,
			})
		}

		if step.Status == models.StepStatusCompleted {
			response.CurrentStep = step.StepNumber
		}

		if step.Status == models.StepStatusFailed {
			anyFailed = true
		}

		if step.Status != models.StepStatusCompleted {
			allCompleted = false
		}
	}

	switch {
	case anyFailed:
		response.Status = "recovery_failed"
	case allCompleted:
		response.Status = "recovery_completed"
	}

	return response
}

func writeServiceError(w http.ResponseWriter, err error) {

	status := http.StatusInternalServerError

	switch {
	case errors.Is(err, sql.ErrNoRows):
		status = http.StatusNotFound

	case errors.Is(err, services.ErrInvalidInput):
		status = http.StatusBadRequest

	case errors.Is(err, services.ErrUnsupportedRecoveryAction):
		status = http.StatusBadRequest
	}

	respondError(w, status, err.Error())
}
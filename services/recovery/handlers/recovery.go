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

type RecoveryService interface {
	StartRecovery(workflowID, incidentID string) (*models.Recovery, error)
	GetRecovery(id string) (*models.Recovery, error)
	ListRecoveries() ([]*models.Recovery, error)
}

type StartRecoveryRequest struct {
	WorkflowID string `json:"workflow_id"`
	IncidentID string `json:"incident_id"`
}

type RecoveryHandler struct {
	service RecoveryService
}

func NewRecoveryHandler(service RecoveryService) *RecoveryHandler {
	return &RecoveryHandler{service: service}
}

func (h *RecoveryHandler) Start(w http.ResponseWriter, r *http.Request) {
	var request StartRecoveryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	recovery, err := h.service.StartRecovery(request.WorkflowID, request.IncidentID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, recovery)
}

func (h *RecoveryHandler) Status(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/recovery/status/")
	recovery, err := h.service.GetRecovery(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, recovery)
}

func (h *RecoveryHandler) History(w http.ResponseWriter, r *http.Request) {
	recoveries, err := h.service.ListRecoveries()
	if err != nil {
		writeServiceError(w, err)
		return
	}

	if recoveries == nil {
		recoveries = []*models.Recovery{}
	}
	writeJSON(w, http.StatusOK, recoveries)
}

func writeServiceError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, sql.ErrNoRows) {
		status = http.StatusNotFound
	} else if errors.Is(err, services.ErrInvalidInput) {
		status = http.StatusBadRequest
	}
	writeError(w, status, err.Error())
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

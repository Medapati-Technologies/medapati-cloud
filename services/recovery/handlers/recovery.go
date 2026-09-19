package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	sharedhttp "github.com/medapati-cloud/medapati-cloud/pkg/http"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

type RecoveryService interface {
	StartRecovery(plan services.RecoveryPlan) (*models.Recovery, error)
	GetRecovery(id string) (*models.Recovery, error)
	ListRecoveries() ([]*models.Recovery, error)
}

type StartRecoveryRequest struct {
	WorkflowID    string `json:"workflowId"`
	IncidentID    string `json:"incidentId"`
	ServiceName   string `json:"serviceName"`
	TraceID       string `json:"traceId"`
	CorrelationID string `json:"correlationId,omitempty"`

	Action string `json:"action"`
	Target string `json:"target"`
}

type RecoveryHandler struct {
	service RecoveryService
}

func NewRecoveryHandler(
	service RecoveryService,
) *RecoveryHandler {
	return &RecoveryHandler{
		service: service,
	}
}

func (h *RecoveryHandler) Start(
	w http.ResponseWriter,
	r *http.Request,
) {

	if h == nil || h.service == nil {
		sharedhttp.Error(
			w,
			http.StatusInternalServerError,
			"recovery service is unavailable",
		)
		return
	}

	defer r.Body.Close()

	var request StartRecoveryRequest

	if err := json.NewDecoder(
		r.Body,
	).Decode(&request); err != nil {

		sharedhttp.Error(
			w,
			http.StatusBadRequest,
			"invalid request body",
		)
		return
	}

	recovery, err := h.service.StartRecovery(
		services.RecoveryPlan{
			WorkflowID:    strings.TrimSpace(request.WorkflowID),
			IncidentID:    strings.TrimSpace(request.IncidentID),
			ServiceName:   strings.TrimSpace(request.ServiceName),
			TraceID:       strings.TrimSpace(request.TraceID),
			CorrelationID: strings.TrimSpace(request.CorrelationID),
			Action:        strings.TrimSpace(request.Action),
			Target:        strings.TrimSpace(request.Target),
		},
	)

	if err != nil {
		writeServiceError(w, err)
		return
	}

	sharedhttp.JSON(
		w,
		http.StatusCreated,
		"recovery completed",
		recovery,
	)
}

func (h *RecoveryHandler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {

	if h == nil || h.service == nil {
		sharedhttp.Error(
			w,
			http.StatusInternalServerError,
			"recovery service is unavailable",
		)
		return
	}

	recovery, err := h.service.GetRecovery(
		r.PathValue("id"),
	)

	if err != nil {
		writeServiceError(w, err)
		return
	}

	sharedhttp.JSON(
		w,
		http.StatusOK,
		"recovery found",
		recovery,
	)
}

func (h *RecoveryHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {

	if h == nil || h.service == nil {
		sharedhttp.Error(
			w,
			http.StatusInternalServerError,
			"recovery service is unavailable",
		)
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

	sharedhttp.JSON(
		w,
		http.StatusOK,
		"recoveries listed",
		recoveries,
	)
}

func writeServiceError(
	w http.ResponseWriter,
	err error,
) {

	status := http.StatusInternalServerError

	switch {
	case errors.Is(err, sql.ErrNoRows):
		status = http.StatusNotFound

	case errors.Is(
		err,
		services.ErrInvalidInput,
	):
		status = http.StatusBadRequest

	case errors.Is(
		err,
		services.ErrUnsupportedRecoveryAction,
	):
		status = http.StatusBadRequest
	}

	sharedhttp.Error(
		w,
		status,
		err.Error(),
	)
}
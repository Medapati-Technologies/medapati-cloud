package handlers

import (
	"database/sql"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	shareddb "github.com/medapati-cloud/medapati-cloud/pkg/database"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/validator"
)

type Handler struct {
	manager *validator.Manager

	// db and nc are held only so /health can report on them.
	db *sql.DB
	nc *sharednats.Client
}

func NewHandler(manager *validator.Manager, db *sql.DB, nc *sharednats.Client) *Handler {
	return &Handler{
		manager: manager,
		db:      db,
		nc:      nc,
	}
}

// Health handles GET /health, returning 503 with per-dependency detail when degraded.
func (h *Handler) Health(c *gin.Context) {

	dbStatus := "ok"
	if h.db == nil {
		dbStatus = "not configured"
	} else if err := shareddb.HealthCheck(h.db); err != nil {
		dbStatus = "down"
	}

	// NATS is not optional: the service is event-driven both ways.
	natsStatus := "ok"
	if h.nc == nil {
		natsStatus = "not configured"
	}

	if dbStatus != "ok" || natsStatus != "ok" {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":   "degraded",
			"database": dbStatus,
			"nats":     natsStatus,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type triggerValidationRequest struct {
	TraceID         string `json:"traceId"`
	RecoveryTraceID string `json:"recoveryTraceId"`
	CorrelationID   string `json:"correlationId"`
	IncidentID      string `json:"incidentId"`
	Target          string `json:"target"`
	Status          string `json:"status"`
	InitiatedBy     string `json:"initiatedBy"`
}

// createValidationRequest is the body for POST /validations.
type createValidationRequest struct {
	TraceID         string `json:"traceId"`
	RecoveryTraceID string `json:"recoveryTraceId"`
	CorrelationID   string `json:"correlationId"`
	RecoveryID      string `json:"recoveryId"`
	IncidentID      string `json:"incidentId"`
	Target          string `json:"target"`
	Status          string `json:"status"`
	InitiatedBy     string `json:"initiatedBy"`
}

// requestIDOf reads the request ID; a type assertion would panic without the middleware.
func requestIDOf(c *gin.Context) string {
	v, ok := c.Get("requestId")
	if !ok {
		return ""
	}
	s, _ := v.(string)
	return s
}

// CreateValidation handles POST /validations.
func (h *Handler) CreateValidation(c *gin.Context) {

	var body createValidationRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body: " + err.Error()})
		return
	}

	// recoveryId is what the validation is about, so a missing one is a 400.
	if body.RecoveryID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "recoveryId is required"})
		return
	}

	// traceId identifies the record; this service may never mint one.
	if body.TraceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "traceId is required"})
		return
	}

	payload := models.RecoveryPayload{
		RecoveryID:  body.RecoveryID,
		IncidentID:  body.IncidentID,
		Target:      body.Target,
		TraceID:     body.RecoveryTraceID,
		Status:      body.Status,
		InitiatedBy: body.InitiatedBy,
		RequestID:   requestIDOf(c),
	}

	validation, err := h.manager.RunValidation(payload, body.TraceID, body.CorrelationID)
	if err != nil {
		c.JSON(statusForError(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, validation)
}

// TriggerValidation handles POST /validate/:recoveryId.
func (h *Handler) TriggerValidation(c *gin.Context) {

	recoveryID := c.Param("recoveryId")

	var body triggerValidationRequest
	if err := c.ShouldBindJSON(&body); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body: " + err.Error()})
		return
	}

	if body.TraceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "traceId is required"})
		return
	}

	payload := models.RecoveryPayload{
		RecoveryID:  recoveryID,
		IncidentID:  body.IncidentID,
		Target:      body.Target,
		TraceID:     body.RecoveryTraceID,
		Status:      body.Status,
		InitiatedBy: body.InitiatedBy,
		RequestID:   requestIDOf(c),
	}

	validation, err := h.manager.RunValidation(payload, body.TraceID, body.CorrelationID)
	if err != nil {
		c.JSON(statusForError(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, validation)
}

func (h *Handler) ListValidations(c *gin.Context) {
	c.JSON(http.StatusOK, h.manager.ListValidations())
}

// GetValidation handles GET /validations/:traceId.
func (h *Handler) GetValidation(c *gin.Context) {

	validation, exists := h.manager.GetValidation(c.Param("traceId"))

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "validation not found"})
		return
	}

	c.JSON(http.StatusOK, validation)
}

func (h *Handler) GetValidationByRecoveryID(c *gin.Context) {

	recoveryID := c.Param("recoveryId")
	validation, exists := h.manager.GetByRecoveryID(recoveryID)

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "no validation found for this recovery"})
		return
	}

	c.JSON(http.StatusOK, validation)
}

// GetValidationStatus returns only the frontend-facing verdict for a recovery.
func (h *Handler) GetValidationStatus(c *gin.Context) {
	validation, exists := h.manager.GetByRecoveryID(c.Param("recoveryId"))
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "no validation found for this recovery"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": validation.Status})
}

func statusForError(err error) int {
	if errors.Is(err, validator.ErrMissingTraceID) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

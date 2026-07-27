package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"medapati-cloud/internal/models"
	"medapati-cloud/internal/validator"
)

type Handler struct {
	manager *validator.Manager
}

func NewHandler(manager *validator.Manager) *Handler {
	return &Handler{
		manager: manager,
	}
}

// Per the shared contracts reference (section 10): every service must
// expose GET /health returning exactly {"status":"ok"} with HTTP 200.
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type triggerValidationRequest struct {
	IncidentID  string `json:"incidentId"`
	ServiceName string `json:"serviceName"`
	InitiatedBy string `json:"initiatedBy"`
}

// TriggerValidation handles POST /validate/:recoveryId — runs a
// validation on demand (e.g. manual re-validation, or a client that
// doesn't go through the RecoveryCompleted event path). This mirrors
// what handleRecoveryEvent does when it receives a real event.
func (h *Handler) TriggerValidation(c *gin.Context) {

	recoveryID := c.Param("recoveryId")
	requestID, _ := c.Get("requestId")

	var body triggerValidationRequest
	_ = c.ShouldBindJSON(&body) // optional body — empty is fine, defaults apply

	payload := models.RecoveryPayload{
		RecoveryID:  recoveryID,
		IncidentID:  body.IncidentID,
		ServiceName: body.ServiceName,
		InitiatedBy: body.InitiatedBy,
		RequestID:   requestID.(string),
	}

	validation, err := h.manager.RunValidation(payload, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, validation)
}

func (h *Handler) ListValidations(c *gin.Context) {
	c.JSON(http.StatusOK, h.manager.ListValidations())
}

func (h *Handler) GetValidation(c *gin.Context) {

	id := c.Param("id")
	validation, exists := h.manager.GetValidation(id)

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

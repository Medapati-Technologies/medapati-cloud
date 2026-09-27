package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/catalog"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/profiles"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/scenario"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/simulator"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/taxonomy"
)

type Handler struct {
	manager   *simulator.Manager
	profiles  *profiles.Manager
	scenarios *scenario.Generator
}

func NewHandler(manager *simulator.Manager, profileMgr *profiles.Manager, scenarioGen *scenario.Generator) *Handler {
	return &Handler{
		manager:   manager,
		profiles:  profileMgr,
		scenarios: scenarioGen,
	}
}

// ---------------------------------------------------------------------------
// Failure Execution Engine (ad-hoc, catalog-driven)
// ---------------------------------------------------------------------------

type startSimulationRequest struct {
	Params         map[string]interface{} `json:"params"`
	ScheduledFor   *time.Time             `json:"scheduledFor"`
	RepeatCount    int                    `json:"repeatCount"`
	RepeatInterval int                    `json:"repeatIntervalMs"`
}

func (h *Handler) StartSimulation(c *gin.Context) {

	scenarioID := c.Param("scenarioId")
	requestID := requestIDFromContext(c)
	traceID := traceIDFromContext(c)

	var body startSimulationRequest
	_ = c.ShouldBindJSON(&body) // optional body — empty is fine, defaults apply

	simulation, err := h.manager.StartSimulation(
		scenarioID,
		simulator.StartOptions{
			Params:         body.Params,
			ScheduledFor:   body.ScheduledFor,
			RepeatCount:    body.RepeatCount,
			RepeatInterval: body.RepeatInterval,
		},
		"alpha-team",
		requestID,
		traceID,
	)

	if err != nil {
		writeStartSimulationError(c, err)
		return
	}

	c.JSON(http.StatusAccepted, simulation)
}

func (h *Handler) TriggerFailure(c *gin.Context) {

	scenarioID := c.Param("id")
	requestID := requestIDFromContext(c)
	traceID := traceIDFromContext(c)

	// Validate that the requested failure exists in the catalog.
	if _, exists := catalog.GetScenarioByID(scenarioID); !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "failure not found in catalog",
		})
		return
	}

	// Frontend trigger is intentionally one-shot:
	// no parameters, no scheduling, no repetition.
	simulation, err := h.manager.StartSimulation(
		scenarioID,
		simulator.StartOptions{},
		"frontend",
		requestID,
		traceID,
	)

	if err != nil {
		writeStartSimulationError(c, err)
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message":      "failure triggered successfully",
		"simulationId": simulation.SimulationID,
		"scenarioId":   simulation.ScenarioID,
		"scenarioName": simulation.ScenarioName,
		"category":     simulation.Category,
		"severity":     simulation.Severity,
		"state":        simulation.State,
	})
}

func (h *Handler) ListSimulations(c *gin.Context) {
	simulations := h.manager.ListSimulations()
	c.JSON(http.StatusOK, simulations)
}

func (h *Handler) GetSimulation(c *gin.Context) {

	id := c.Param("id")
	simulation, exists := h.manager.GetSimulation(id)

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "simulation not found"})
		return
	}

	c.JSON(http.StatusOK, simulation)
}

func (h *Handler) CancelSimulation(c *gin.Context) {

	id := c.Param("id")
	ok := h.manager.CancelSimulation(id)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "simulation not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "simulation cancelled"})
}

// ---------------------------------------------------------------------------
// Failure Catalog Management
// ---------------------------------------------------------------------------

func (h *Handler) GetCatalog(c *gin.Context) {
	c.JSON(http.StatusOK, catalog.GetAllScenarios())
}

func (h *Handler) GetCatalogEntry(c *gin.Context) {
	entry, exists := catalog.GetScenarioByID(c.Param("id"))
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "catalog entry not found"})
		return
	}
	c.JSON(http.StatusOK, entry)
}

func (h *Handler) GetTaxonomy(c *gin.Context) {
	c.JSON(http.StatusOK, taxonomy.GetAllCategories())
}

// ---------------------------------------------------------------------------
// Simulation Profile Management
// ---------------------------------------------------------------------------

type createProfileRequest struct {
	Name           string                 `json:"name" binding:"required"`
	Description    string                 `json:"description"`
	CatalogID      string                 `json:"catalogId" binding:"required"`
	ParamOverrides map[string]interface{} `json:"paramOverrides"`
	RepeatCount    int                    `json:"repeatCount"`
	RepeatInterval int                    `json:"repeatIntervalMs"`
	Tags           []string               `json:"tags"`
}

func (h *Handler) CreateProfile(c *gin.Context) {
	var body createProfileRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile, err := h.profiles.Create(profiles.CreateInput{
		Name:           body.Name,
		Description:    body.Description,
		CatalogID:      body.CatalogID,
		ParamOverrides: body.ParamOverrides,
		RepeatCount:    body.RepeatCount,
		RepeatInterval: body.RepeatInterval,
		Tags:           body.Tags,
		CreatedBy:      "alpha-team",
	})

	if err != nil {
		writeProfileError(c, err)
		return
	}

	c.JSON(http.StatusCreated, profile)
}

func (h *Handler) ListProfiles(c *gin.Context) {
	c.JSON(http.StatusOK, h.profiles.List())
}

func (h *Handler) GetProfile(c *gin.Context) {
	profile, exists := h.profiles.Get(c.Param("id"))
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
		return
	}
	c.JSON(http.StatusOK, profile)
}

type updateProfileRequest struct {
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	CatalogID      string                 `json:"catalogId"`
	ParamOverrides map[string]interface{} `json:"paramOverrides"`
	RepeatCount    int                    `json:"repeatCount"`
	RepeatInterval int                    `json:"repeatIntervalMs"`
	Tags           []string               `json:"tags"`
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var body updateProfileRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile, err := h.profiles.Update(c.Param("id"), profiles.UpdateInput{
		Name:           body.Name,
		Description:    body.Description,
		CatalogID:      body.CatalogID,
		ParamOverrides: body.ParamOverrides,
		RepeatCount:    body.RepeatCount,
		RepeatInterval: body.RepeatInterval,
		Tags:           body.Tags,
	})

	if err != nil {
		writeProfileError(c, err)
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (h *Handler) DeleteProfile(c *gin.Context) {
	if !h.profiles.Delete(c.Param("id")) {
		c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "profile deleted"})
}

func writeProfileError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, profiles.ErrProfileNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, profiles.ErrCatalogEntryNotFound), errors.Is(err, profiles.ErrNameRequired),
		errors.Is(err, simulator.ErrInvalidParam):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

// ---------------------------------------------------------------------------
// Failure Scenario Generation
// ---------------------------------------------------------------------------

func (h *Handler) GenerateScenario(c *gin.Context) {
	profileID := c.Param("profileId")

	plan, err := h.scenarios.Generate(profileID, "alpha-team")
	if err != nil {
		switch {
		case errors.Is(err, scenario.ErrProfileNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, scenario.ErrCatalogEntryNotFound), errors.Is(err, simulator.ErrInvalidParam):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, plan)
}

func (h *Handler) ListScenarioPlans(c *gin.Context) {
	c.JSON(http.StatusOK, h.scenarios.List())
}

func (h *Handler) GetScenarioPlan(c *gin.Context) {
	plan, exists := h.scenarios.Get(c.Param("id"))
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "scenario plan not found"})
		return
	}
	c.JSON(http.StatusOK, plan)
}

// ExecuteScenarioPlan runs the Failure Execution Engine against a
// previously generated ScenarioPlan, tying Simulation Profile Management +
// Failure Scenario Generation directly into simulation execution.
func (h *Handler) ExecuteScenarioPlan(c *gin.Context) {
	planID := c.Param("id")
	requestID := requestIDFromContext(c)
	traceID := traceIDFromContext(c)

	plan, exists := h.scenarios.Get(planID)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "scenario plan not found"})
		return
	}

	simulation, err := h.manager.StartSimulation(
		plan.CatalogID,
		simulator.StartOptions{
			Params:         plan.FinalParams,
			RepeatCount:    plan.RepeatCount,
			RepeatInterval: plan.RepeatInterval,
			ProfileID:      plan.ProfileID,
			PlanID:         plan.PlanID,
		},
		"alpha-team",
		requestID,
		traceID,
	)

	if err != nil {
		writeStartSimulationError(c, err)
		return
	}

	_ = h.scenarios.MarkExecuted(planID)

	c.JSON(http.StatusAccepted, simulation)
}

// ---------------------------------------------------------------------------
// Health
// ---------------------------------------------------------------------------

// Health implements the platform-wide health contract exactly:
// GET /health -> 200 {"status":"ok"}. Docker/CI/monitoring across every
// service in Medapati Cloud depend on this exact response body.
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// requestIDFromContext safely reads the request ID set by
// middleware.RequestID(), falling back to "" if that middleware wasn't
// registered (e.g. a handler exercised directly in a unit test).
func requestIDFromContext(c *gin.Context) string {
	if v, exists := c.Get("requestId"); exists {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// writeStartSimulationError maps a StartSimulation error to the right HTTP
// status using errors.Is rather than direct equality, because
// simulator.ValidateAllowedKeys wraps ErrInvalidParam with extra context
// via fmt.Errorf("%w: ...") — a plain switch-on-value check against the
// sentinel would miss that wrapped error and incorrectly fall through to
// 500 Internal Server Error instead of 400 Bad Request.
func writeStartSimulationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, simulator.ErrScenarioNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, simulator.ErrInvalidParam), errors.Is(err, simulator.ErrInvalidSchedule):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

// traceIDFromContext safely reads the trace ID set by middleware.TraceID(),
// falling back to "" if that middleware wasn't registered (e.g. a handler
// exercised directly in a unit test).
func traceIDFromContext(c *gin.Context) string {
	if v, exists := c.Get("traceId"); exists {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/profiles"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/scenario"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/simulator"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/storage"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	store := storage.NewMemoryStore()
	manager := simulator.NewManager(store, nil) // no NATS in tests
	profileMgr := profiles.NewManager(store)
	scenarioGen := scenario.NewGenerator(store, store)
	h := NewHandler(manager, profileMgr, scenarioGen)

	r := gin.New()
	r.GET("/health", h.Health)
	r.GET("/taxonomy", h.GetTaxonomy)
	r.GET("/catalog", h.GetCatalog)
	r.GET("/catalog/:id", h.GetCatalogEntry)
	r.POST("/simulate/start/:scenarioId", h.StartSimulation)
	r.POST("/failures/:id/trigger", h.TriggerFailure)
	r.GET("/simulate", h.ListSimulations)
	r.GET("/simulation/:id", h.GetSimulation)
	r.POST("/simulation/:id/cancel", h.CancelSimulation)
	r.POST("/profiles", h.CreateProfile)
	r.GET("/profiles", h.ListProfiles)
	r.GET("/profiles/:id", h.GetProfile)
	r.PUT("/profiles/:id", h.UpdateProfile)
	r.DELETE("/profiles/:id", h.DeleteProfile)
	r.POST("/scenarios/generate/:profileId", h.GenerateScenario)
	r.GET("/scenarios", h.ListScenarioPlans)
	r.GET("/scenarios/:id", h.GetScenarioPlan)
	r.POST("/scenarios/:id/execute", h.ExecuteScenarioPlan)

	return r
}

func doJSON(t *testing.T, r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()

	var reader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal request body: %v", err)
		}
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHealth_MatchesPlatformContract(t *testing.T) {
	r := newTestRouter()

	w := doJSON(t, r, http.MethodGet, "/health", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf(`expected exactly {"status":"ok"}, got %v`, body)
	}
}

func TestCatalogAndTaxonomyEndpoints(t *testing.T) {
	r := newTestRouter()

	w := doJSON(t, r, http.MethodGet, "/catalog", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from /catalog, got %d", w.Code)
	}

	w = doJSON(t, r, http.MethodGet, "/catalog/high-cpu", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from /catalog/high-cpu, got %d", w.Code)
	}

	w = doJSON(t, r, http.MethodGet, "/catalog/does-not-exist", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown catalog entry, got %d", w.Code)
	}

	w = doJSON(t, r, http.MethodGet, "/taxonomy", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from /taxonomy, got %d", w.Code)
	}
}

func TestAdHocSimulationLifecycle(t *testing.T) {
	r := newTestRouter()

	w := doJSON(t, r, http.MethodPost, "/simulate/start/high-cpu", map[string]interface{}{
		"params": map[string]interface{}{"targetPercent": 60},
	})
	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202 starting a simulation, got %d: %s", w.Code, w.Body.String())
	}

	var sim map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &sim); err != nil {
		t.Fatalf("failed to unmarshal simulation: %v", err)
	}
	simID, _ := sim["simulationId"].(string)
	if simID == "" {
		t.Fatal("expected a simulationId in the response")
	}

	w = doJSON(t, r, http.MethodGet, "/simulation/"+simID, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 getting simulation, got %d", w.Code)
	}

	w = doJSON(t, r, http.MethodGet, "/simulate", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 listing simulations, got %d", w.Code)
	}

	w = doJSON(t, r, http.MethodPost, "/simulation/"+simID+"/cancel", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 cancelling simulation, got %d", w.Code)
	}

	w = doJSON(t, r, http.MethodPost, "/simulate/start/does-not-exist", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown scenario, got %d", w.Code)
	}
}

// TestProfileToScenarioToExecutionFlow is the service-level test covering
// the full Sprint 05–07 chain: Simulation Profile Management -> Failure
// Scenario Generation -> Failure Execution Engine.
func TestProfileToScenarioToExecutionFlow(t *testing.T) {
	r := newTestRouter()

	// 1. Create a profile.
	w := doJSON(t, r, http.MethodPost, "/profiles", map[string]interface{}{
		"name":      "Nightly CPU Spike",
		"catalogId": "high-cpu",
		"paramOverrides": map[string]interface{}{
			"targetPercent": 70,
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating profile, got %d: %s", w.Code, w.Body.String())
	}
	var profile map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &profile)
	profileID, _ := profile["profileId"].(string)
	if profileID == "" {
		t.Fatal("expected a profileId in the response")
	}

	// 2. List + get it back.
	w = doJSON(t, r, http.MethodGet, "/profiles", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 listing profiles, got %d", w.Code)
	}
	w = doJSON(t, r, http.MethodGet, "/profiles/"+profileID, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 getting profile, got %d", w.Code)
	}

	// 3. Generate a scenario plan from the profile.
	w = doJSON(t, r, http.MethodPost, "/scenarios/generate/"+profileID, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 generating scenario, got %d: %s", w.Code, w.Body.String())
	}
	var plan map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &plan)
	planID, _ := plan["planId"].(string)
	if planID == "" {
		t.Fatal("expected a planId in the response")
	}
	if plan["status"] != "READY" {
		t.Errorf("expected freshly generated plan to be READY, got %v", plan["status"])
	}

	// 4. Execute the plan through the Failure Execution Engine.
	w = doJSON(t, r, http.MethodPost, "/scenarios/"+planID+"/execute", nil)
	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202 executing plan, got %d: %s", w.Code, w.Body.String())
	}
	var sim map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &sim)
	if sim["profileId"] != profileID {
		t.Errorf("expected simulation to carry the originating profileId, got %v", sim["profileId"])
	}
	if sim["planId"] != planID {
		t.Errorf("expected simulation to carry the originating planId, got %v", sim["planId"])
	}

	// 5. Plan should now show as EXECUTED.
	w = doJSON(t, r, http.MethodGet, "/scenarios/"+planID, nil)
	json.Unmarshal(w.Body.Bytes(), &plan)
	if plan["status"] != "EXECUTED" {
		t.Errorf("expected plan status EXECUTED after execution, got %v", plan["status"])
	}

	// 6. Clean up: deleting the profile should succeed.
	w = doJSON(t, r, http.MethodDelete, "/profiles/"+profileID, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting profile, got %d", w.Code)
	}
}

func TestCreateProfile_RejectsMissingRequiredFields(t *testing.T) {
	r := newTestRouter()

	w := doJSON(t, r, http.MethodPost, "/profiles", map[string]interface{}{
		"description": "missing name and catalogId",
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing required fields, got %d", w.Code)
	}
}

func TestGenerateScenario_UnknownProfile(t *testing.T) {
	r := newTestRouter()

	w := doJSON(t, r, http.MethodPost, "/scenarios/generate/prof-does-not-exist", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown profile, got %d", w.Code)
	}
}

func TestTriggerFailure_ValidFailure(t *testing.T) {
	r := newTestRouter()

	w := doJSON(
		t,
		r,
		http.MethodPost,
		"/failures/dns-failure/trigger",
		nil,
	)

	if w.Code != http.StatusAccepted {
		t.Fatalf(
			"expected 202, got %d: %s",
			w.Code,
			w.Body.String(),
		)
	}

	var body map[string]interface{}

	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if body["scenarioId"] != "dns-failure" {
		t.Errorf(
			"expected scenarioId dns-failure, got %v",
			body["scenarioId"],
		)
	}

	if body["scenarioName"] != "DNS Resolution Failure" {
		t.Errorf(
			"expected scenarioName DNS Resolution Failure, got %v",
			body["scenarioName"],
		)
	}
}

func TestTriggerFailure_InvalidFailure(t *testing.T) {
	r := newTestRouter()

	w := doJSON(
		t,
		r,
		http.MethodPost,
		"/failures/not-a-real-failure/trigger",
		nil,
	)

	if w.Code != http.StatusNotFound {
		t.Fatalf(
			"expected 404, got %d: %s",
			w.Code,
			w.Body.String(),
		)
	}
}

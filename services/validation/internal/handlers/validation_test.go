package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/middleware"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/validator"
)

// Exercises the HTTP layer end to end with a real router and manager.

func newRouter(t *testing.T, healthURLs string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	// NewManager reads VALIDATION_HEALTH_URLS at construction.
	t.Setenv("VALIDATION_HEALTH_URLS", healthURLs)

	manager := validator.NewManager(storage.NewMemoryStore(), nil)
	h := NewHandler(manager, nil, nil)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.GET("/health", h.Health)
	r.GET("/validations", h.ListValidations)
	r.GET("/validations/:id", h.GetValidation)
	r.GET("/validations/by-recovery/:recoveryId", h.GetValidationByRecoveryID)
	r.POST("/validations", h.CreateValidation)
	r.POST("/validate/:recoveryId", h.TriggerValidation)
	return r
}

func do(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeValidation(t *testing.T, w *httptest.ResponseRecorder) models.Validation {
	t.Helper()
	var v models.Validation
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("response was not a Validation: %v -- body: %s", err, w.Body.String())
	}
	return v
}

func TestCreateValidation_PassesWhenServiceHealthy(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer up.Close()

	r := newRouter(t, "payments="+up.URL)

	w := do(r, http.MethodPost, "/validations",
		`{"recoveryId":"rec-1","incidentId":"inc-1","serviceName":"payments","initiatedBy":"test"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if got := decodeValidation(t, w); got.Status != models.StatusPassed {
		t.Errorf("expected passed, got %s (%s)", got.Status, got.Message)
	}
}

// A recovery whose service is still down must come back failed.
func TestCreateValidation_FailsWhenServiceUnhealthy(t *testing.T) {
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer down.Close()

	r := newRouter(t, "payments="+down.URL)

	w := do(r, http.MethodPost, "/validations",
		`{"recoveryId":"rec-2","serviceName":"payments"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
	v := decodeValidation(t, w)
	if v.Status != models.StatusFailed {
		t.Errorf("expected failed, got %s", v.Status)
	}
	if v.Message == "" {
		t.Error("a failed validation must say why")
	}
}

func TestCreateValidation_RejectsMissingRecoveryID(t *testing.T) {
	r := newRouter(t, "")

	w := do(r, http.MethodPost, "/validations", `{"serviceName":"payments"}`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 without recoveryId, got %d", w.Code)
	}
}

func TestCreateValidation_RejectsMalformedJSON(t *testing.T) {
	r := newRouter(t, "")

	w := do(r, http.MethodPost, "/validations", `{"recoveryId":`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 on bad JSON, got %d", w.Code)
	}
}

func TestTriggerValidation_StillWorks(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer up.Close()

	r := newRouter(t, "payments="+up.URL)

	w := do(r, http.MethodPost, "/validate/rec-3", `{"serviceName":"payments"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if got := decodeValidation(t, w).RecoveryID; got != "rec-3" {
		t.Errorf("recoveryId should come from the URL, got %q", got)
	}
}

// A missing request ID must never take the request down.
func TestTriggerValidation_SurvivesMissingRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("VALIDATION_HEALTH_URLS", "")

	manager := validator.NewManager(storage.NewMemoryStore(), nil)
	h := NewHandler(manager, nil, nil)

	r := gin.New() // deliberately WITHOUT middleware.RequestID()
	r.POST("/validate/:recoveryId", h.TriggerValidation)

	w := do(r, http.MethodPost, "/validate/rec-4", `{"serviceName":"payments"}`)

	if w.Code == http.StatusInternalServerError {
		t.Fatal("handler blew up when the request ID middleware was absent")
	}
}

func TestGetValidation_RoundTrip(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer up.Close()

	r := newRouter(t, "payments="+up.URL)

	created := decodeValidation(t, do(r, http.MethodPost, "/validations",
		`{"recoveryId":"rec-5","serviceName":"payments"}`))

	w := do(r, http.MethodGet, "/validations/"+created.ValidationID, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if got := decodeValidation(t, w).ValidationID; got != created.ValidationID {
		t.Errorf("got the wrong record: %s", got)
	}
}

func TestGetValidation_NotFound(t *testing.T) {
	r := newRouter(t, "")

	if w := do(r, http.MethodGet, "/validations/val-does-not-exist", ""); w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGetByRecoveryID_NotFound(t *testing.T) {
	r := newRouter(t, "")

	if w := do(r, http.MethodGet, "/validations/by-recovery/rec-nope", ""); w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGetByRecoveryID_FindsIt(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer up.Close()

	r := newRouter(t, "payments="+up.URL)
	do(r, http.MethodPost, "/validations", `{"recoveryId":"rec-6","serviceName":"payments"}`)

	w := do(r, http.MethodGet, "/validations/by-recovery/rec-6", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestListValidations_ReturnsJSONArray(t *testing.T) {
	r := newRouter(t, "")

	w := do(r, http.MethodGet, "/validations", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var out []models.Validation
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Errorf("expected a JSON array, got %s", w.Body.String())
	}
}

// With no dependencies configured, /health must report degraded.
func TestHealth_ReportsDegradedWithoutDependencies(t *testing.T) {
	r := newRouter(t, "")

	w := do(r, http.MethodGet, "/health", "")
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 with no DB and no NATS, got %d: %s", w.Code, w.Body.String())
	}

	var body map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["status"] != "degraded" {
		t.Errorf("expected degraded, got %q", body["status"])
	}
	if body["database"] == "ok" {
		t.Error("database reported ok when none is configured")
	}
}

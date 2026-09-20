package handlers

import (
	"context"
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

type acceptedIncidentState struct{}

func (acceptedIncidentState) UpdateState(context.Context, string, string) error { return nil }

// Exercises the HTTP layer end to end with a real router and manager.

func newRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	manager := validator.NewManager(storage.NewMemoryStore(), nil, acceptedIncidentState{})
	h := NewHandler(manager, nil, nil)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.GET("/health", h.Health)
	r.GET("/validations", h.ListValidations)
	r.GET("/validations/:traceId", h.GetValidation)
	r.GET("/validations/by-recovery/:recoveryId", h.GetValidationByRecoveryID)
	r.GET("/validations/by-recovery/:recoveryId/status", h.GetValidationStatus)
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

func TestCreateValidation_PassesCompletedRecovery(t *testing.T) {
	r := newRouter(t)

	w := do(r, http.MethodPost, "/validations",
		`{"traceId":"trace-1","recoveryTraceId":"trace-1","recoveryId":"rec-1","incidentId":"inc-1","target":"payments","status":"completed","initiatedBy":"test"}`)

	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "NATS is not connected") {
		t.Fatalf("expected publish error, got %d: %s", w.Code, w.Body.String())
	}
	w = do(r, http.MethodGet, "/validations/by-recovery/rec-1", "")
	if got := decodeValidation(t, w); got.Status != models.StatusPassed {
		t.Errorf("expected passed, got %s (%s)", got.Status, got.Message)
	}
	var response map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if _, ok := response["status"]; !ok {
		t.Errorf("response missing status: %s", w.Body.String())
	}
	if _, ok := response["validationStatus"]; ok {
		t.Errorf("response still exposes validationStatus: %s", w.Body.String())
	}
	if string(response["status"]) != `"success"` {
		t.Errorf("expected frontend success verdict, got %s", response["status"])
	}
	if string(response["message"]) != `"payments passed validation - 4 of 4 checks passed"` {
		t.Errorf("response missing validation summary: %s", w.Body.String())
	}
	var checks []models.CheckResult
	if err := json.Unmarshal(response["checks"], &checks); err != nil || len(checks) != 4 {
		t.Errorf("response missing four validation checks: %s", w.Body.String())
	}
	full := do(r, http.MethodGet, "/validations/by-recovery/rec-1", "")
	if full.Code != http.StatusOK {
		t.Fatalf("full validation API returned %d: %s", full.Code, full.Body.String())
	}
	if got := decodeValidation(t, full); got.Status != models.StatusPassed || got.Message != "payments passed validation - 4 of 4 checks passed" || len(got.Checks) != 4 {
		t.Errorf("full validation API omitted result details: %+v", got)
	}
	status := do(r, http.MethodGet, "/validations/by-recovery/rec-1/status", "")
	if status.Code != http.StatusOK || strings.TrimSpace(status.Body.String()) != `{"status":"success"}` {
		t.Errorf("unexpected status-only response: %d %s", status.Code, status.Body.String())
	}
}

func TestGetValidationStatus_InProgressAndUnknown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := validator.NewManager(storage.NewMemoryStore(), nil, acceptedIncidentState{})
	if err := manager.MarkInProgress(models.RecoveryPayload{RecoveryID: "rec-progress", Target: "payments"}, "trace-progress"); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/validations/by-recovery/:recoveryId/status", NewHandler(manager, nil, nil).GetValidationStatus)

	progress := do(r, http.MethodGet, "/validations/by-recovery/rec-progress/status", "")
	if progress.Code != http.StatusOK || strings.TrimSpace(progress.Body.String()) != `{"status":"in_progress"}` {
		t.Errorf("unexpected in-progress response: %d %s", progress.Code, progress.Body.String())
	}
	unknown := do(r, http.MethodGet, "/validations/by-recovery/unknown/status", "")
	if unknown.Code != http.StatusNotFound {
		t.Errorf("unknown recovery should return 404, got %d %s", unknown.Code, unknown.Body.String())
	}
}

func TestCreateValidation_FailsWhenRecoveryReportsFailure(t *testing.T) {
	r := newRouter(t)

	w := do(r, http.MethodPost, "/validations",
		`{"traceId":"trace-2","recoveryTraceId":"trace-2","recoveryId":"rec-2","incidentId":"inc-2","target":"payments","status":"failed"}`)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 without NATS, got %d", w.Code)
	}
	w = do(r, http.MethodGet, "/validations/by-recovery/rec-2", "")
	v := decodeValidation(t, w)
	if v.Status != models.StatusFailed {
		t.Errorf("expected failed, got %s", v.Status)
	}
	if v.Message == "" {
		t.Error("a failed validation must say why")
	}
	status := do(r, http.MethodGet, "/validations/by-recovery/rec-2/status", "")
	if status.Code != http.StatusOK || strings.TrimSpace(status.Body.String()) != `{"status":"failed"}` {
		t.Errorf("unexpected failed status response: %d %s", status.Code, status.Body.String())
	}
}

func TestCreateValidation_RejectsMissingRecoveryID(t *testing.T) {
	r := newRouter(t)

	w := do(r, http.MethodPost, "/validations", `{"traceId":"trace-x","target":"payments"}`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 without recoveryId, got %d", w.Code)
	}
}

func TestCreateValidation_RejectsMissingTraceID(t *testing.T) {
	r := newRouter(t)

	w := do(r, http.MethodPost, "/validations", `{"recoveryId":"rec-9","target":"payments"}`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 without traceId, got %d", w.Code)
	}
}

func TestTriggerValidation_RejectsMissingTraceID(t *testing.T) {
	r := newRouter(t)

	w := do(r, http.MethodPost, "/validate/rec-9", `{"target":"payments"}`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 without traceId, got %d", w.Code)
	}
}

func TestCreateValidation_RejectsMalformedJSON(t *testing.T) {
	r := newRouter(t)

	w := do(r, http.MethodPost, "/validations", `{"recoveryId":`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 on bad JSON, got %d", w.Code)
	}
}

func TestTriggerValidation_StillWorks(t *testing.T) {
	r := newRouter(t)

	w := do(r, http.MethodPost, "/validate/rec-3", `{"traceId":"trace-3","recoveryTraceId":"trace-3","incidentId":"inc-3","target":"payments","status":"completed"}`)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 without NATS, got %d: %s", w.Code, w.Body.String())
	}
	w = do(r, http.MethodGet, "/validations/by-recovery/rec-3", "")
	if got := decodeValidation(t, w).RecoveryID; got != "rec-3" {
		t.Errorf("recoveryId should come from the URL, got %q", got)
	}
}

// A missing request ID must never take the request down.
func TestTriggerValidation_SurvivesMissingRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := validator.NewManager(storage.NewMemoryStore(), nil, acceptedIncidentState{})
	h := NewHandler(manager, nil, nil)

	r := gin.New() // deliberately WITHOUT middleware.RequestID()
	r.POST("/validate/:recoveryId", h.TriggerValidation)

	w := do(r, http.MethodPost, "/validate/rec-4", `{"traceId":"trace-4","target":"payments"}`)

	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "NATS is not connected") {
		t.Fatalf("expected publish error without a request ID, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetValidation_RoundTrip(t *testing.T) {
	r := newRouter(t)

	if w := do(r, http.MethodPost, "/validations",
		`{"traceId":"trace-5","recoveryTraceId":"trace-5","recoveryId":"rec-5","incidentId":"inc-5","target":"payments","status":"completed"}`); w.Code != http.StatusInternalServerError {
		t.Fatalf("expected publish error, got %d", w.Code)
	}

	w := do(r, http.MethodGet, "/validations/trace-5", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if got := decodeValidation(t, w).TraceID; got != "trace-5" {
		t.Errorf("got the wrong record: %s", got)
	}
}

func TestGetValidation_NotFound(t *testing.T) {
	r := newRouter(t)

	if w := do(r, http.MethodGet, "/validations/val-does-not-exist", ""); w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGetByRecoveryID_NotFound(t *testing.T) {
	r := newRouter(t)

	if w := do(r, http.MethodGet, "/validations/by-recovery/rec-nope", ""); w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGetByRecoveryID_FindsIt(t *testing.T) {
	r := newRouter(t)
	do(r, http.MethodPost, "/validations", `{"traceId":"trace-6","recoveryTraceId":"trace-6","recoveryId":"rec-6","incidentId":"inc-6","target":"payments","status":"completed"}`)

	w := do(r, http.MethodGet, "/validations/by-recovery/rec-6", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestListValidations_ReturnsJSONArray(t *testing.T) {
	r := newRouter(t)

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
	r := newRouter(t)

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

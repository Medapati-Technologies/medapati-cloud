package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnalyzeImpactHandlerInvalidJSON(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/impact/analyze",
		strings.NewReader(`invalid json`),
	)

	rec := httptest.NewRecorder()

	AnalyzeImpactHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestAnalyzeImpactHandlerMissingFields(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/impact/analyze",
		strings.NewReader(`{"incident_id":"","service":""}`),
	)

	rec := httptest.NewRecorder()

	AnalyzeImpactHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestAnalyzeImpactHandlerWrongMethod(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/impact/analyze",
		nil,
	)

	rec := httptest.NewRecorder()

	AnalyzeImpactHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", rec.Code)
	}
}

func TestGetImpactHandlerMissingID(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/impact/",
		nil,
	)

	rec := httptest.NewRecorder()

	GetImpactHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestGetImpactHandlerWrongMethod(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/impact/INC001",
		nil,
	)

	rec := httptest.NewRecorder()

	GetImpactHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", rec.Code)
	}
}

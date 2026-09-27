package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnalyzeImpactHandler(t *testing.T) {
	body := `{
		"incident_id": "INC001",
		"service": "User Service"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/impact/analyze",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	AnalyzeImpactHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}

	if !strings.Contains(rec.Body.String(), "INC001") {
		t.Fatalf(
			"expected response to contain INC001, got %q",
			rec.Body.String(),
		)
	}
}

func TestGetImpactHandler(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/impact/INC001",
		nil,
	)

	rec := httptest.NewRecorder()

	GetImpactHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}

	if !strings.Contains(rec.Body.String(), "INC001") {
		t.Fatalf(
			"expected response to contain INC001, got %q",
			rec.Body.String(),
		)
	}
}

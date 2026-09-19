package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

type stubService struct {
	lastPlan services.RecoveryPlan
	recovery *models.Recovery
	err      error
}

func (s *stubService) StartRecovery(plan services.RecoveryPlan) (*models.Recovery, error) {
	s.lastPlan = plan
	return s.recovery, s.err
}

func (s *stubService) GetRecovery(string) (*models.Recovery, error) {
	return s.recovery, s.err
}

func (s *stubService) ListRecoveries() ([]*models.Recovery, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []*models.Recovery{s.recovery}, nil
}

func TestStart_ReadsCamelCaseRequest(t *testing.T) {
	stub := &stubService{recovery: &models.Recovery{RecoveryID: "rec-1"}}
	handler := NewRecoveryHandler(stub)

	body := `{"workflowId":"wf-1","incidentId":"inc-1","serviceName":"payments","traceId":"trace-1"}`
	rec := httptest.NewRecorder()
	handler.Start(rec, httptest.NewRequest(http.MethodPost, "/recoveries", strings.NewReader(body)))

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if stub.lastPlan.ServiceName != "payments" || stub.lastPlan.TraceID != "trace-1" {
		t.Errorf("request not decoded into the plan: %+v", stub.lastPlan)
	}
}

func TestStart_RejectsInvalidBody(t *testing.T) {
	handler := NewRecoveryHandler(&stubService{})

	rec := httptest.NewRecorder()
	handler.Start(rec, httptest.NewRequest(http.MethodPost, "/recoveries", strings.NewReader("not json")))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestStart_InvalidInputIsBadRequest(t *testing.T) {
	handler := NewRecoveryHandler(&stubService{err: services.ErrInvalidInput})

	rec := httptest.NewRecorder()
	handler.Start(rec, httptest.NewRequest(http.MethodPost, "/recoveries", strings.NewReader(`{}`)))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGet_ReturnsCamelCaseResponse(t *testing.T) {
	stub := &stubService{recovery: &models.Recovery{RecoveryID: "rec-1", ServiceName: "payments"}}
	handler := NewRecoveryHandler(stub)

	req := httptest.NewRequest(http.MethodGet, "/recoveries/rec-1", nil)
	req.SetPathValue("id", "rec-1")
	rec := httptest.NewRecorder()
	handler.Get(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var response struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("response did not decode: %v", err)
	}
	if _, ok := response.Data["recoveryId"]; !ok {
		t.Errorf("expected camelCase recoveryId, got keys %v", response.Data)
	}
}

func TestList_ReturnsRecoveries(t *testing.T) {
	handler := NewRecoveryHandler(&stubService{recovery: &models.Recovery{RecoveryID: "rec-1"}})

	rec := httptest.NewRecorder()
	handler.List(rec, httptest.NewRequest(http.MethodGet, "/recoveries", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

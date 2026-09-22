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

func (s *stubService) GetSteps(string) ([]*models.RecoveryStep, error) {
	return nil, s.err
}

func (s *stubService) LatestRecoveryID() (string, error) {
	return "rec-1", s.err
}

func (s *stubService) GetStatements(string) (*models.RecoveryStatements, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &models.RecoveryStatements{RecoveryID: "rec-1"}, nil
}

func TestStart_ReadsCamelCaseRequest(t *testing.T) {
	stub := &stubService{recovery: &models.Recovery{RecoveryID: "rec-1"}}
	handler := NewRecoveryHandler(stub)

	body := `{"workflowId":"wf-1","incidentId":"inc-1","traceId":"trace-1","action":"restart_service","target":"payments"}`
	rec := httptest.NewRecorder()
	handler.Start(rec, httptest.NewRequest(http.MethodPost, "/recoveries", strings.NewReader(body)))

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if stub.lastPlan.Target != "payments" || stub.lastPlan.TraceID != "trace-1" {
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
	stub := &stubService{recovery: &models.Recovery{RecoveryID: "rec-1"}}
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

func TestStatements_ReturnsDocument(t *testing.T) {
	handler := NewRecoveryHandler(&stubService{})

	req := httptest.NewRequest(http.MethodGet, "/recoveries/rec-1/statements", nil)
	req.SetPathValue("id", "rec-1")
	rec := httptest.NewRecorder()
	handler.Statements(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

func TestBuildRecoveryStatusResponse_InProgress(t *testing.T) {
	response := buildRecoveryStatusResponse([]*models.RecoveryStep{
		{StepNumber: 1, Status: models.StepStatusCompleted, Description: "Recovery completed"},
		{StepNumber: 2, Status: models.StepStatusCompleted, Description: "Payment service recovered successfully"},
		{StepNumber: 3, Status: models.StepStatusInProgress, Description: "Restart initiated"},
	})

	if response.Status != "in_progress" || response.CurrentStep != 2 {
		t.Errorf("expected in_progress / current_step 2, got %s / %d", response.Status, response.CurrentStep)
	}

	if len(response.Steps) != 3 || response.Steps[2].Message != "Restart initiated" {
		t.Errorf("unexpected steps: %+v", response.Steps)
	}
}

func TestBuildRecoveryStatusResponse_NotCompleteWhileStepsRemain(t *testing.T) {
	response := buildRecoveryStatusResponse([]*models.RecoveryStep{
		{StepNumber: 1, Status: models.StepStatusCompleted, Description: "Recovery completed"},
		{StepNumber: 2, Status: models.StepStatusPending, Description: "Payment service recovered successfully"},
		{StepNumber: 3, Status: models.StepStatusPending, Description: "Restart initiated"},
	})

	if response.Status != "in_progress" {
		t.Errorf("must stay in_progress while steps remain, got %s", response.Status)
	}

	if len(response.Steps) != 1 {
		t.Errorf("steps that have not started must not be listed, got %+v", response.Steps)
	}
}

func TestBuildRecoveryStatusResponse_Completed(t *testing.T) {
	response := buildRecoveryStatusResponse([]*models.RecoveryStep{
		{StepNumber: 1, Status: models.StepStatusCompleted, Description: "Recovery completed"},
		{StepNumber: 2, Status: models.StepStatusCompleted, Description: "Payment service recovered successfully"},
		{StepNumber: 3, Status: models.StepStatusCompleted, Description: "Restart initiated"},
	})

	if response.Status != "recovery_completed" || response.CurrentStep != 3 {
		t.Errorf("expected recovery_completed / 3, got %s / %d", response.Status, response.CurrentStep)
	}
}
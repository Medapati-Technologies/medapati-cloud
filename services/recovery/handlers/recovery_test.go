package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

type recoveryServiceFake struct {
	started    *models.Recovery
	found      *models.Recovery
	history    []*models.Recovery
	startErr   error
	getErr     error
	historyErr error
}

func (f *recoveryServiceFake) StartRecovery(workflowID, incidentID string) (*models.Recovery, error) {
	if f.startErr != nil {
		return nil, f.startErr
	}
	f.started = &models.Recovery{WorkflowID: workflowID, IncidentID: incidentID}
	return f.started, nil
}

func (f *recoveryServiceFake) GetRecovery(string) (*models.Recovery, error) {
	return f.found, f.getErr
}

func (f *recoveryServiceFake) ListRecoveries() ([]*models.Recovery, error) {
	return f.history, f.historyErr
}

func TestStartReturnsCreatedRecovery(t *testing.T) {
	service := &recoveryServiceFake{}
	handler := NewRecoveryHandler(service)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/recovery/start", bytes.NewBufferString(`{"workflow_id":"workflow-1","incident_id":"incident-1"}`))

	handler.Start(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	if service.started == nil {
		t.Fatal("service was not called")
	}
	if service.started.WorkflowID != "workflow-1" || service.started.IncidentID != "incident-1" {
		t.Fatalf("started recovery = %+v", service.started)
	}
}

func TestStartMapsValidationError(t *testing.T) {
	handler := NewRecoveryHandler(&recoveryServiceFake{startErr: services.ErrInvalidInput})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/recovery/start", bytes.NewBufferString(`{}`))

	handler.Start(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestStartRejectsMalformedJSON(t *testing.T) {
	handler := NewRecoveryHandler(&recoveryServiceFake{})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/recovery/start", bytes.NewBufferString("{"))

	handler.Start(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestStatusReturnsRecovery(t *testing.T) {
	found := &models.Recovery{RecoveryID: "rec-1"}
	handler := NewRecoveryHandler(&recoveryServiceFake{found: found})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/recovery/status/rec-1", nil)

	handler.Status(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var response models.Recovery
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.RecoveryID != found.RecoveryID {
		t.Fatalf("recovery ID = %q, want %q", response.RecoveryID, found.RecoveryID)
	}
}

func TestStatusMapsNotFoundError(t *testing.T) {
	handler := NewRecoveryHandler(&recoveryServiceFake{getErr: sql.ErrNoRows})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/recovery/status/missing", nil)

	handler.Status(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestStatusMapsUnexpectedError(t *testing.T) {
	handler := NewRecoveryHandler(&recoveryServiceFake{getErr: errors.New("database unavailable")})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/recovery/status/rec-1", nil)

	handler.Status(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestHistoryReturnsRecoveries(t *testing.T) {
	history := []*models.Recovery{{RecoveryID: "rec-1"}}
	handler := NewRecoveryHandler(&recoveryServiceFake{history: history})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/recovery/history", nil)

	handler.History(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var response []*models.Recovery
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(response) != 1 || response[0].RecoveryID != "rec-1" {
		t.Fatalf("history response = %+v", response)
	}
}

func TestHistoryReturnsEmptyArrayForNoRecoveries(t *testing.T) {
	handler := NewRecoveryHandler(&recoveryServiceFake{})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/recovery/history", nil)

	handler.History(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if recorder.Body.String() != "[]\n" {
		t.Fatalf("body = %q, want empty JSON array", recorder.Body.String())
	}
}

func TestHistoryMapsUnexpectedError(t *testing.T) {
	handler := NewRecoveryHandler(&recoveryServiceFake{historyErr: errors.New("database unavailable")})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/recovery/history", nil)

	handler.History(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

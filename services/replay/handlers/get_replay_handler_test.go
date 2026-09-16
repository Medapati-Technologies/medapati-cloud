package handlers

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/replay/models"
)

type fakeReplayService struct {
	timeline *models.ReplayTimeline
	traceIDs []string
	err      error
}

func (f fakeReplayService) GetReplayTimeline(string) (*models.ReplayTimeline, error) {
	return f.timeline, f.err
}

func (f fakeReplayService) ListTraceIDs() ([]string, error) {
	return f.traceIDs, f.err
}

func TestListTraceIDsHandlerReturnsTraceIDs(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/replay/all", nil)
	res := httptest.NewRecorder()

	NewListTraceIDsHandler(fakeReplayService{traceIDs: []string{"trace-123", "trace-456"}})(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}
	if got := strings.TrimSpace(res.Body.String()); got != `{"trace_ids":["trace-123","trace-456"]}` {
		t.Fatalf("unexpected response: %s", got)
	}
}

func TestListTraceIDsHandlerReturnsEmptyList(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/replay/all", nil)
	res := httptest.NewRecorder()

	NewListTraceIDsHandler(fakeReplayService{})(res, req)

	if got := strings.TrimSpace(res.Body.String()); got != `{"trace_ids":[]}` {
		t.Fatalf("unexpected response: %s", got)
	}
}

func TestListTraceIDsHandlerPropagatesServiceFailure(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/replay/all", nil)
	res := httptest.NewRecorder()

	NewListTraceIDsHandler(fakeReplayService{err: errors.New("service failed")})(res, req)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", res.Code)
	}
	if !strings.Contains(res.Body.String(), "service failed") {
		t.Fatalf("expected service error in response, got %s", res.Body.String())
	}
}

func TestListTraceIDsHandlerLogsSuccessAndFailure(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	defer slog.SetDefault(previous)

	req := httptest.NewRequest(http.MethodGet, "/replay/all", nil)
	NewListTraceIDsHandler(fakeReplayService{traceIDs: []string{"trace-123"}})(httptest.NewRecorder(), req)
	NewListTraceIDsHandler(fakeReplayService{err: errors.New("service failed")})(httptest.NewRecorder(), req)

	logOutput := output.String()
	if !strings.Contains(logOutput, "method=ListTraceIDs") || !strings.Contains(logOutput, "status=succeeded") || !strings.Contains(logOutput, "status=failed") {
		t.Fatalf("expected handler lifecycle logs, got %s", logOutput)
	}
}

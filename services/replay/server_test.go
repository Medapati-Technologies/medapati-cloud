package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/replay/models"
	"github.com/medapati-cloud/medapati-cloud/services/replay/service"
)

type routeReplayRepository struct{}

func (routeReplayRepository) GetEventsByTraceID(string) ([]events.Event, error) {
	return []events.Event{{EventID: "event-1", Timestamp: time.Now().UTC()}}, nil
}

func (routeReplayRepository) ListTraceIDs() ([]string, error) {
	return []string{"trace-from-all"}, nil
}

func (routeReplayRepository) FindByTraceID(string) (*models.ReplaySession, error) {
	return nil, nil
}

func (routeReplayRepository) CreateSession(string, events.Event) error { return nil }
func (routeReplayRepository) AppendEvent(string, events.Event) error   { return nil }

func TestReplayRoutesDoNotCaptureAllAsTraceID(t *testing.T) {
	svc := service.NewReplayService(routeReplayRepository{})
	mux := newReplayMux(&replayServer{}, svc)

	request := httptest.NewRequest(http.MethodGet, "/replay/all", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected /replay/all to use list handler, got %d: %s", response.Code, response.Body.String())
	}
}

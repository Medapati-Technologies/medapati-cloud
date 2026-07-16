package service

import (
	"testing"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

type mockRepo struct{}

func (m *mockRepo) GetEventsByTraceID(TraceID string) ([]events.Event, error) {
	return []events.Event{
		{EventID: "3", TraceID: TraceID, EventType: "RecoveryStarted", Timestamp: time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC)},
		{EventID: "1", TraceID: TraceID, EventType: "DetectionCreated", Timestamp: time.Date(2026, 1, 1, 10, 5, 0, 0, time.UTC)},
		{EventID: "2", TraceID: TraceID, EventType: "IncidentCreated", Timestamp: time.Date(2026, 1, 1, 10, 15, 0, 0, time.UTC)},
	}, nil
}

func TestGetReplayTimeline(t *testing.T) {
	svc := NewReplayService(&mockRepo{})
	timeline, err := svc.GetReplayTimeline("TRACE-001")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range timeline.Events {
		t.Logf("%s - %s", e.Timestamp, e.EventType)
	}
}

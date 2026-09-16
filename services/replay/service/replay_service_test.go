package service

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/replay/models"
)

// mockRepo is an in-memory stand-in for the Repository layer.
type mockRepo struct {
	sessions map[string]*models.ReplaySession
	stored   map[string][]events.Event
	created  int
	appended int
	listErr  error
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		sessions: map[string]*models.ReplaySession{},
		stored:   map[string][]events.Event{},
	}
}

func (m *mockRepo) GetEventsByTraceID(traceID string) ([]events.Event, error) {
	if evts, ok := m.stored[traceID]; ok {
		return evts, nil
	}
	// Default fixture: deliberately out of chronological order.
	return []events.Event{
		{EventID: "3", TraceID: traceID, EventType: "RecoveryStarted", Timestamp: time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC)},
		{EventID: "1", TraceID: traceID, EventType: "DetectionCreated", Timestamp: time.Date(2026, 1, 1, 10, 5, 0, 0, time.UTC)},
		{EventID: "2", TraceID: traceID, EventType: "IncidentCreated", Timestamp: time.Date(2026, 1, 1, 10, 15, 0, 0, time.UTC)},
	}, nil
}

func (m *mockRepo) ListTraceIDs() ([]string, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	traceIDs := make([]string, 0, len(m.sessions))
	for traceID := range m.sessions {
		traceIDs = append(traceIDs, traceID)
	}
	return traceIDs, nil
}

func TestListTraceIDs(t *testing.T) {
	repo := newMockRepo()
	repo.sessions["TRACE-B"] = &models.ReplaySession{TraceID: "TRACE-B"}
	repo.sessions["TRACE-A"] = &models.ReplaySession{TraceID: "TRACE-A"}

	traceIDs, err := NewReplayService(repo).ListTraceIDs()
	if err != nil {
		t.Fatal(err)
	}
	if len(traceIDs) != 2 {
		t.Fatalf("expected 2 trace IDs, got %d", len(traceIDs))
	}
}

func TestListTraceIDsPropagatesRepositoryError(t *testing.T) {
	wantErr := errors.New("repository unavailable")
	repo := newMockRepo()
	repo.listErr = wantErr

	_, err := NewReplayService(repo).ListTraceIDs()
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestListTraceIDsLogsSuccessAndFailure(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	defer slog.SetDefault(previous)

	repo := newMockRepo()
	if _, err := NewReplayService(repo).ListTraceIDs(); err != nil {
		t.Fatal(err)
	}
	repo.listErr = errors.New("repository unavailable")
	if _, err := NewReplayService(repo).ListTraceIDs(); err == nil {
		t.Fatal("expected repository error")
	}

	logOutput := output.String()
	if !strings.Contains(logOutput, "method=ListTraceIDs") || !strings.Contains(logOutput, "status=succeeded") || !strings.Contains(logOutput, "status=failed") {
		t.Fatalf("expected service lifecycle logs, got %s", logOutput)
	}
}

func (m *mockRepo) FindByTraceID(traceID string) (*models.ReplaySession, error) {
	return m.sessions[traceID], nil
}

func (m *mockRepo) CreateSession(traceID string, event events.Event) error {
	m.sessions[traceID] = &models.ReplaySession{TraceID: traceID, EventCount: 1}
	m.stored[traceID] = []events.Event{event}
	m.created++
	return nil
}

func (m *mockRepo) AppendEvent(traceID string, event events.Event) error {
	m.stored[traceID] = append(m.stored[traceID], event)
	m.sessions[traceID].EventCount = len(m.stored[traceID])
	m.appended++
	return nil
}

func TestGetReplayTimeline(t *testing.T) {
	svc := NewReplayService(newMockRepo())

	timeline, err := svc.GetReplayTimeline("TRACE-001")
	if err != nil {
		t.Fatal(err)
	}
	if timeline.TotalEvents != 3 {
		t.Fatalf("expected 3 events, got %d", timeline.TotalEvents)
	}
	// Events must come back sorted ascending by timestamp.
	for i := 1; i < len(timeline.Events); i++ {
		if timeline.Events[i].Timestamp.Before(timeline.Events[i-1].Timestamp) {
			t.Fatalf("events are not sorted chronologically at index %d", i)
		}
	}
}

func TestGetReplayTimelineRejectsEmptyTraceID(t *testing.T) {
	svc := NewReplayService(newMockRepo())
	if _, err := svc.GetReplayTimeline(""); err != ErrTraceIDRequired {
		t.Fatalf("expected ErrTraceIDRequired, got %v", err)
	}
}

func TestProcessEventCreatesThenAppends(t *testing.T) {
	repo := newMockRepo()
	svc := NewReplayService(repo)

	first := events.Event{EventID: "e1", TraceID: "TRACE-X", EventType: "TelemetryCreated", Timestamp: time.Now().UTC()}
	if err := svc.ProcessEvent(first); err != nil {
		t.Fatal(err)
	}
	if repo.created != 1 || repo.appended != 0 {
		t.Fatalf("expected 1 create and 0 appends, got created=%d appended=%d", repo.created, repo.appended)
	}

	second := events.Event{EventID: "e2", TraceID: "TRACE-X", EventType: "DetectionCreated", Timestamp: time.Now().UTC()}
	if err := svc.ProcessEvent(second); err != nil {
		t.Fatal(err)
	}
	if repo.created != 1 || repo.appended != 1 {
		t.Fatalf("expected 1 create and 1 append, got created=%d appended=%d", repo.created, repo.appended)
	}
	if repo.sessions["TRACE-X"].EventCount != 2 {
		t.Fatalf("expected EventCount 2, got %d", repo.sessions["TRACE-X"].EventCount)
	}
}

func TestProcessEventRejectsMissingTraceID(t *testing.T) {
	svc := NewReplayService(newMockRepo())
	if err := svc.ProcessEvent(events.Event{EventID: "e1"}); err != ErrTraceIDRequired {
		t.Fatalf("expected ErrTraceIDRequired, got %v", err)
	}
}

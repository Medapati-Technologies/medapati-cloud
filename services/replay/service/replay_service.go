// services/replay/service/replay_service.go
package service

import (
	"errors"
	"log/slog"
	"sort"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/replay/models"
)

// ErrTraceIDRequired is returned when a replay is requested without a trace id.
var ErrTraceIDRequired = errors.New("TraceID cannot be empty")

// ErrNoEventsFound is returned when a trace id has no stored events.
var ErrNoEventsFound = errors.New("no events found for trace id")

// ReplayRepository defines what the Service needs from the Repository layer.
// FindByTraceID returns (nil, nil) when the trace has no session yet.
type ReplayRepository interface {
	GetEventsByTraceID(traceID string) ([]events.Event, error)
	ListTraceIDs() ([]string, error)
	FindByTraceID(traceID string) (*models.ReplaySession, error)
	CreateSession(traceID string, event events.Event) error
	AppendEvent(traceID string, event events.Event) error
}

// ReplayService contains the business logic of the Replay module.
type ReplayService struct {
	repo ReplayRepository
}

// NewReplayService creates a new ReplayService.
func NewReplayService(repo ReplayRepository) *ReplayService {
	return &ReplayService{repo: repo}
}

// ProcessEvent is the ingestion path: it takes an event delivered over NATS,
// decides whether its trace already has a replay session, and either appends
// the event to the existing session or creates a new one. All persistence is
// delegated to the Repository.
func (s *ReplayService) ProcessEvent(event events.Event) error {
	slog.Info("replay operation started", "trace_id", event.TraceID, "component", "service", "method", "ProcessEvent", "status", "started")
	if event.TraceID == "" {
		slog.Error("replay operation failed", "trace_id", event.TraceID, "component", "service", "method", "ProcessEvent", "status", "failed", "error", ErrTraceIDRequired)
		return ErrTraceIDRequired
	}

	session, err := s.repo.FindByTraceID(event.TraceID)
	if err != nil {
		slog.Error("replay operation failed", "trace_id", event.TraceID, "component", "service", "method", "ProcessEvent", "status", "failed", "error", err)
		return err
	}

	if session != nil {
		err = s.repo.AppendEvent(event.TraceID, event)
	} else {
		err = s.repo.CreateSession(event.TraceID, event)
	}

	if err != nil {
		slog.Error("replay operation failed", "trace_id", event.TraceID, "component", "service", "method", "ProcessEvent", "status", "failed", "error", err)
		return err
	}

	slog.Info("replay operation completed", "trace_id", event.TraceID, "component", "service", "method", "ProcessEvent", "status", "succeeded")
	return nil
}

// GetReplayTimeline retrieves events for a trace ID, sorts them
// chronologically, and builds the ReplayTimeline.
func (s *ReplayService) GetReplayTimeline(traceID string) (*models.ReplayTimeline, error) {
	slog.Info("replay operation started", "trace_id", traceID, "component", "service", "method", "GetReplayTimeline", "status", "started")
	if traceID == "" {
		slog.Error("replay operation failed", "trace_id", traceID, "component", "service", "method", "GetReplayTimeline", "status", "failed", "error", ErrTraceIDRequired)
		return nil, ErrTraceIDRequired
	}

	evts, err := s.repo.GetEventsByTraceID(traceID)
	if err != nil {
		slog.Error("replay operation failed", "trace_id", traceID, "component", "service", "method", "GetReplayTimeline", "status", "failed", "error", err)
		return nil, err
	}

	if len(evts) == 0 {
		slog.Error("replay operation failed", "trace_id", traceID, "component", "service", "method", "GetReplayTimeline", "status", "failed", "error", ErrNoEventsFound)
		return nil, ErrNoEventsFound
	}

	sort.Slice(evts, func(i, j int) bool {
		return evts[i].Timestamp.Before(evts[j].Timestamp)
	})

	timeline := &models.ReplayTimeline{
		TraceID:       traceID,
		CorrelationID: firstCorrelationID(evts),
		StartTime:     evts[0].Timestamp.String(),
		EndTime:       evts[len(evts)-1].Timestamp.String(),
		TotalEvents:   len(evts),
		Events:        evts,
	}

	slog.Info("replay operation completed", "trace_id", traceID, "component", "service", "method", "GetReplayTimeline", "status", "succeeded")
	return timeline, nil
}

// ListTraceIDs returns every distinct trace ID stored by Replay.
func (s *ReplayService) ListTraceIDs() ([]string, error) {
	slog.Info("replay operation started", "component", "service", "method", "ListTraceIDs", "status", "started")

	traceIDs, err := s.repo.ListTraceIDs()
	if err != nil {
		slog.Error("replay operation failed", "component", "service", "method", "ListTraceIDs", "status", "failed", "error", err)
		return nil, err
	}

	slog.Info("replay operation completed", "component", "service", "method", "ListTraceIDs", "status", "succeeded")
	return traceIDs, nil
}

// firstCorrelationID returns the first non-empty correlation id in the trace.
// Events upstream of correlation-service carry no correlation id, so it is
// only populated once correlation has happened.
func firstCorrelationID(evts []events.Event) string {
	for _, e := range evts {
		if e.CorrelationID != "" {
			return e.CorrelationID
		}
	}
	return ""
}

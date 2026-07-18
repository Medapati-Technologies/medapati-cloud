// services/replay/service/replay_service.go
package service

import (
	"errors"
	"sort"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/replay/models"
)

// ReplayRepository defines what the Service needs from the Repository layer.
type ReplayRepository interface {
	GetEventsByTraceID(TraceID string) ([]events.Event, error)
}

// ReplayService contains the business logic of the Replay module.
type ReplayService struct {
	repo ReplayRepository
}

// NewReplayService creates a new ReplayService.
func NewReplayService(repo ReplayRepository) *ReplayService {
	return &ReplayService{repo: repo}
}

// GetReplayTimeline retrieves events for a trace ID, sorts them
// chronologically, and builds the ReplayTimeline.
func (s *ReplayService) GetReplayTimeline(TraceID string) (*models.ReplayTimeline, error) {
	if TraceID == "" {
		return nil, errors.New("TraceID cannot be empty")
	}

	evts, err := s.repo.GetEventsByTraceID(TraceID)
	if err != nil {
		return nil, err
	}

	if len(evts) == 0 {
		return nil, errors.New("no events found for trace id")
	}

	sort.Slice(evts, func(i, j int) bool {
		return evts[i].Timestamp.Before(evts[j].Timestamp)
	})

	timeline := &models.ReplayTimeline{
		TraceID:     TraceID,
		StartTime:   evts[0].Timestamp.String(),
		EndTime:     evts[len(evts)-1].Timestamp.String(),
		TotalEvents: len(evts),
		Events:      evts,
	}

	return timeline, nil
}

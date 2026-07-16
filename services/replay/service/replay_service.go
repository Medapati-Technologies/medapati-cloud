// services/replay/service/replay_service.go
package service

import (
	"errors"
	"sort"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

// ReplayTimeline is the structure the Service builds and hands to the Handler.
type ReplayTimeline struct {
	TraceID string         `json:"trace_id"`
	Events  []events.Event `json:"events"`
}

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

// GetReplayTimeline retrieves events for a correlation ID, sorts them
// chronologically, and builds the ReplayTimeline.
func (s *ReplayService) GetReplayTimeline(TraceID string) (*ReplayTimeline, error) {
	if TraceID == "" {
		return nil, errors.New("TraceID cannot be empty")
	}

	evts, err := s.repo.GetEventsByTraceID(TraceID)
	if err != nil {
		return nil, err
	}

	if len(evts) == 0 {
		return nil, errors.New("no events found for correlation id")
	}

	sort.Slice(evts, func(i, j int) bool {
		return evts[i].Timestamp.Before(evts[j].Timestamp)
	})

	timeline := &ReplayTimeline{
		TraceID: TraceID,
		Events:  evts,
	}

	return timeline, nil
}

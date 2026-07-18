// services/replay/repository/dummy_repository.go
package repository

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

// DummyReplayRepository is a development-time stand-in for
// PostgresReplayRepository. It returns a fixed set of NATS events sharing
// the requested trace ID until real database access is available.
type DummyReplayRepository struct{}

// NewDummyReplayRepository creates a new DummyReplayRepository.
func NewDummyReplayRepository() *DummyReplayRepository {
	return &DummyReplayRepository{}
}

// GetEventsByTraceID returns 8 dummy events sharing traceID, deliberately
// out of chronological order so the Service's sort step has something to do.
func (r *DummyReplayRepository) GetEventsByTraceID(traceID string) ([]events.Event, error) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)

	return []events.Event{
		{EventID: "evt-8", EventType: "ValidationCompleted", Source: "dummy-repository", TraceID: traceID, Version: events.VersionV1, Timestamp: base.Add(35 * time.Minute)},
		{EventID: "evt-1", EventType: "TelemetryCreated", Source: "dummy-repository", TraceID: traceID, Version: events.VersionV1, Timestamp: base},
		{EventID: "evt-7", EventType: "RecoveryCompleted", Source: "dummy-repository", TraceID: traceID, Version: events.VersionV1, Timestamp: base.Add(30 * time.Minute)},
		{EventID: "evt-2", EventType: "DetectionCreated", Source: "dummy-repository", TraceID: traceID, Version: events.VersionV1, Timestamp: base.Add(5 * time.Minute)},
		{EventID: "evt-6", EventType: "WorkflowStarted", Source: "dummy-repository", TraceID: traceID, Version: events.VersionV1, Timestamp: base.Add(25 * time.Minute)},
		{EventID: "evt-3", EventType: "CorrelationCreated", Source: "dummy-repository", TraceID: traceID, Version: events.VersionV1, Timestamp: base.Add(10 * time.Minute)},
		{EventID: "evt-5", EventType: "ImpactCalculated", Source: "dummy-repository", TraceID: traceID, Version: events.VersionV1, Timestamp: base.Add(20 * time.Minute)},
		{EventID: "evt-4", EventType: "IncidentCreated", Source: "dummy-repository", TraceID: traceID, Version: events.VersionV1, Timestamp: base.Add(15 * time.Minute)},
	}, nil
}

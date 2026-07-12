package events

import (
	"fmt"
	"sync"
	"time"
)

type Event struct {
	EventID       string         `json:"event_id"`
	EventType     string         `json:"event_type"`
	Source        string         `json:"source"`
	TraceID       string         `json:"trace_id"`
	CorrelationID string         `json:"correlation_id,omitempty"`
	Timestamp     time.Time      `json:"timestamp"`
	Payload       map[string]any `json:"payload"`
}

type Store struct {
	mu      sync.Mutex
	events  []Event
	counter int
}

func NewStore() *Store {
	return &Store{events: []Event{}}
}


func (s *Store) Publish(eventType, source, traceID, correlationID string, payload map[string]any) Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter++

	ev := Event{
		EventID:       fmt.Sprintf("evt-%03d", s.counter),
		EventType:     eventType,
		Source:        source,
		TraceID:       traceID,
		CorrelationID: correlationID,
		Timestamp:     time.Now().UTC(),
		Payload:       payload,
	}
	s.events = append(s.events, ev)
	return ev
}

func (s *Store) List() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}
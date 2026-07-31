// services/replay/repository/replay.go
package repository

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

type ReplayRepository struct {
	db *sql.DB
}

func NewReplayRepository(db *sql.DB) *ReplayRepository {
	return &ReplayRepository{db: db}
}

// SessionRecord represents a full replay session row.
type SessionRecord struct {
	ID                 string
	TraceID            string
	Status             string
	EventCount         int
	StartedAt          time.Time
	LastEventTimestamp time.Time
	CompletedAt        *time.Time
}

// FindByTraceID checks whether a session already exists for this trace_id.
// Returns sql.ErrNoRows if it doesn't exist — Service uses this to decide
// whether to call CreateSession or AppendEvent.
func (r *ReplayRepository) FindByTraceID(traceID string) (*SessionRecord, error) {
	var s SessionRecord
	err := r.db.QueryRow(`
		SELECT id, trace_id, status, event_count, started_at, last_event_timestamp, completed_at
		FROM replay_sessions WHERE trace_id = $1
	`, traceID).Scan(&s.ID, &s.TraceID, &s.Status, &s.EventCount, &s.StartedAt, &s.LastEventTimestamp, &s.CompletedAt)
	if err != nil {
		return nil, err // caller checks errors.Is(err, sql.ErrNoRows)
	}
	return &s, nil
}

// CreateSession inserts a brand-new replay session with its first event.
func (r *ReplayRepository) CreateSession(traceID string, event events.Event) error {
	eventJSON, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`
		INSERT INTO replay_sessions (trace_id, events, event_count, started_at, last_event_timestamp, source_teams, status)
		VALUES ($1, jsonb_build_array($2::jsonb), 1, $3, $3, ARRAY[$4]::text[], 'RUNNING')
	`, traceID, eventJSON, event.Timestamp, event.Source)
	return err
}

// AppendEvent adds an event to an already-existing session.
func (r *ReplayRepository) AppendEvent(traceID string, event events.Event) error {
	eventJSON, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`
		UPDATE replay_sessions SET
			events               = events || jsonb_build_array($2::jsonb),
			event_count          = event_count + 1,
			last_event_timestamp = $3,
			source_teams         = (SELECT array_agg(DISTINCT t) FROM unnest(source_teams || $4) t),
			updated_at           = NOW()
		WHERE trace_id = $1
	`, traceID, eventJSON, event.Timestamp, event.Source)
	return err
}

// UpdateSession changes session-level fields, e.g. marking it COMPLETED or FAILED.
func (r *ReplayRepository) UpdateSession(traceID string, status string) error {
	_, err := r.db.Exec(`
		UPDATE replay_sessions SET
			status       = $2,
			completed_at = CASE WHEN $2 IN ('COMPLETED','FAILED','CANCELLED') THEN NOW() ELSE completed_at END,
			updated_at   = NOW()
		WHERE trace_id = $1
	`, traceID, status)
	return err
}

// GetEventsByTraceID is the read path for GET /replay/{traceId}.
func (r *ReplayRepository) GetEventsByTraceID(traceID string) ([]events.Event, error) {
	var raw []byte
	err := r.db.QueryRow(`SELECT events FROM replay_sessions WHERE trace_id = $1`, traceID).Scan(&raw)
	if err != nil {
		return nil, err
	}
	var evts []events.Event
	if err := json.Unmarshal(raw, &evts); err != nil {
		return nil, err
	}
	return evts, nil
}

// DeleteSession removes a replay session by its Session ID (the `id` column).
// Used by DELETE /replay/session/{id}.
func (r *ReplayRepository) DeleteSession(id string) error {
	_, err := r.db.Exec(`DELETE FROM replay_sessions WHERE id = $1`, id)
	return err
}

// ListSessions returns all replay sessions, most recently active first.
// Used by GET /replay/history.
func (r *ReplayRepository) ListSessions() ([]SessionRecord, error) {
	rows, err := r.db.Query(`
		SELECT id, trace_id, status, event_count, started_at, last_event_timestamp, completed_at
		FROM replay_sessions ORDER BY last_event_timestamp DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []SessionRecord
	for rows.Next() {
		var s SessionRecord
		if err := rows.Scan(&s.ID, &s.TraceID, &s.Status, &s.EventCount, &s.StartedAt, &s.LastEventTimestamp, &s.CompletedAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sessions, nil
}

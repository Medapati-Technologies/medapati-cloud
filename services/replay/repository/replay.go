// services/replay/repository/replay.go
package repository

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/replay/models"
)

// ReplayRepository is the only data-access layer of the Replay module.
// All replay SQL lives here; the Service and the NATS subscriber never
// touch the database directly.
type ReplayRepository struct {
	db *sql.DB
}

func NewReplayRepository(db *sql.DB) *ReplayRepository {
	return &ReplayRepository{db: db}
}

const sessionColumns = `id, trace_id, COALESCE(correlation_id, ''), status, event_count, started_at, last_event_timestamp, completed_at`

func scanSession(scanner interface {
	Scan(dest ...any) error
}) (*models.ReplaySession, error) {
	var s models.ReplaySession
	err := scanner.Scan(&s.ID, &s.TraceID, &s.CorrelationID, &s.Status,
		&s.EventCount, &s.StartedAt, &s.LastEventTimestamp, &s.CompletedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// FindByTraceID returns the replay session for a trace, or (nil, nil) when
// no session exists yet. Returning a nil session rather than sql.ErrNoRows
// keeps database concerns out of the Service layer.
func (r *ReplayRepository) FindByTraceID(traceID string) (*models.ReplaySession, error) {
	row := r.db.QueryRow(`SELECT `+sessionColumns+` FROM replay_sessions WHERE trace_id = $1`, traceID)

	session, err := scanSession(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return session, nil
}

// CreateSession inserts a brand-new replay session with its first event.
func (r *ReplayRepository) CreateSession(traceID string, event events.Event) error {
	eventJSON, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`
		INSERT INTO replay_sessions (trace_id, correlation_id, events, event_count, started_at, last_event_timestamp, source_teams, status)
		VALUES ($1, NULLIF($5, ''), jsonb_build_array($2::jsonb), 1, $3, $3, ARRAY[$4]::text[], 'RUNNING')
	`, traceID, eventJSON, event.Timestamp, event.Source, event.CorrelationID)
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
			correlation_id       = COALESCE(correlation_id, NULLIF($5, '')),
			source_teams         = (SELECT array_agg(DISTINCT t) FROM unnest(source_teams || ARRAY[$4]::text[]) t),
			updated_at           = NOW()
		WHERE trace_id = $1
	`, traceID, eventJSON, event.Timestamp, event.Source, event.CorrelationID)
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

// GetEventsByTraceID is the read path for GET /replay/{traceID}.
// It returns an empty slice (not an error) when the trace is unknown, so the
// Service decides what "not found" means.
func (r *ReplayRepository) GetEventsByTraceID(traceID string) ([]events.Event, error) {
	var raw []byte
	err := r.db.QueryRow(`SELECT events FROM replay_sessions WHERE trace_id = $1`, traceID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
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
func (r *ReplayRepository) DeleteSession(id string) error {
	_, err := r.db.Exec(`DELETE FROM replay_sessions WHERE id = $1`, id)
	return err
}

// ListSessions returns all replay sessions, most recently active first.
func (r *ReplayRepository) ListSessions() ([]models.ReplaySession, error) {
	rows, err := r.db.Query(`SELECT ` + sessionColumns + ` FROM replay_sessions ORDER BY last_event_timestamp DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []models.ReplaySession
	for rows.Next() {
		session, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, *session)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sessions, nil
}

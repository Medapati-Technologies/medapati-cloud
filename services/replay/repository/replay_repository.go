// services/replay/repository/replay_repository.go
package repository

import (
	"database/sql"
	"errors"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
)

// PostgresReplayRepository is the real Repository layer of the Replay module.
// Eventually it will query PostgreSQL for all NATS events belonging to a
// trace ID. Database access is not available yet, so it only keeps the
// interface ready.
type PostgresReplayRepository struct {
	db *sql.DB
}

// NewPostgresReplayRepository creates a new PostgresReplayRepository.
func NewPostgresReplayRepository(db *sql.DB) *PostgresReplayRepository {
	return &PostgresReplayRepository{db: db}
}

// GetEventsByTraceID will query PostgreSQL for all events belonging to the
// given trace ID once database access is available.
// TODO: implement real database access.
func (r *PostgresReplayRepository) GetEventsByTraceID(traceID string) ([]events.Event, error) {
	return nil, errors.New("database access not implemented yet")
}

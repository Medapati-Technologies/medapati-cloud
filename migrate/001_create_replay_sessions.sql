-- Replay sessions: one row per trace_id, holding every event seen for that trace.
CREATE TABLE IF NOT EXISTS replay_sessions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trace_id                TEXT NOT NULL UNIQUE,
    correlation_id          TEXT,
    status                  VARCHAR(20) NOT NULL DEFAULT 'RUNNING',
    events                  JSONB NOT NULL DEFAULT '[]'::jsonb,
    event_count             INT NOT NULL DEFAULT 0,
    started_at              TIMESTAMPTZ NOT NULL,
    last_event_timestamp    TIMESTAMPTZ NOT NULL,
    completed_at            TIMESTAMPTZ,
    source_teams            TEXT[] NOT NULL DEFAULT '{}',
    schema_version          SMALLINT NOT NULL DEFAULT 1,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_replay_sessions_trace_id ON replay_sessions (trace_id);
CREATE INDEX IF NOT EXISTS idx_replay_sessions_status ON replay_sessions (status);
CREATE INDEX IF NOT EXISTS idx_replay_sessions_last_event ON replay_sessions (last_event_timestamp);
CREATE INDEX IF NOT EXISTS idx_replay_sessions_events_gin ON replay_sessions USING GIN (events);

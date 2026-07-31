CREATE TABLE replay_sessions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trace_id                UUID NOT NULL UNIQUE,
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

CREATE INDEX idx_replay_sessions_status ON replay_sessions (status);
CREATE INDEX idx_replay_sessions_last_event ON replay_sessions (last_event_timestamp);
CREATE INDEX idx_replay_sessions_events_gin ON replay_sessions USING GIN (events);
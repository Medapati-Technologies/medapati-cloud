CREATE TABLE IF NOT EXISTS replay_sessions (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trace_id             TEXT NOT NULL UNIQUE,
    correlation_id       TEXT,
    status               VARCHAR(20) NOT NULL DEFAULT 'RUNNING',
    events               JSONB NOT NULL DEFAULT '[]'::jsonb,
    event_count          INT NOT NULL DEFAULT 0,
    started_at           TIMESTAMPTZ NOT NULL,
    last_event_timestamp TIMESTAMPTZ NOT NULL,
    completed_at         TIMESTAMPTZ,
    source_teams         TEXT[] NOT NULL DEFAULT '{}',
    schema_version       SMALLINT NOT NULL DEFAULT 1,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS workflows (
    id              VARCHAR(80) PRIMARY KEY,
    incident_id     VARCHAR(80) NOT NULL,
    correlation_id  VARCHAR(80) NOT NULL,
    name            VARCHAR(255) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending'
                    CHECK (status IN (
                        'pending',
                        'running',
                        'paused',
                        'completed',
                        'cancelled',
                        'failed'
                    )),
    trigger_source  VARCHAR(50) NOT NULL DEFAULT 'events.impact',
    impact_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

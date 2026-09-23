CREATE TABLE IF NOT EXISTS workflow_events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id  VARCHAR(80) NOT NULL
                 REFERENCES workflows(id) ON DELETE CASCADE,
    event_type   VARCHAR(50) NOT NULL,
    payload      JSONB NOT NULL DEFAULT '{}'::jsonb,
    occurred_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

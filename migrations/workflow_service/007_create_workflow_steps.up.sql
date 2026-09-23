CREATE TABLE IF NOT EXISTS workflow_steps (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id   VARCHAR(80) NOT NULL
                  REFERENCES workflows(id) ON DELETE CASCADE,
    step_order    INTEGER NOT NULL,
    action_type   VARCHAR(100) NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'pending'
                  CHECK (status IN (
                      'pending',
                      'running',
                      'completed',
                      'failed',
                      'skipped'
                  )),
    input         JSONB NOT NULL DEFAULT '{}'::jsonb,
    output        JSONB NOT NULL DEFAULT '{}'::jsonb,
    started_at    TIMESTAMPTZ,
    completed_at  TIMESTAMPTZ,

    UNIQUE (workflow_id, step_order)
);

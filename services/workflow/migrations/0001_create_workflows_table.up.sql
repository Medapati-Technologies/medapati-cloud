-- 0001_create_workflows_table.up.sql
-- Workflow Service schema: workflows, workflow_steps, workflow_events.
-- See Phase 3 (Database Design) for the full rationale.

-- id/incident_id/correlation_id are VARCHAR, not UUID: the shared
-- Medapati Cloud ID contract (Shared Keywords, Variables & Contracts
-- Reference, section 9) mandates prefixed string IDs -- "wf-...",
-- "inc-...", "corr-..." -- not bare UUIDs, so Replay Service can
-- recognize and link them across services. IDs are generated
-- application-side (internal/model.NewWorkflowID /
-- NewCorrelationID), not by the database, so no UUID default here.
CREATE TABLE IF NOT EXISTS workflows (
    id               VARCHAR(80) PRIMARY KEY,
    incident_id      VARCHAR(80) NOT NULL,
    correlation_id   VARCHAR(80) NOT NULL,
    name             VARCHAR(255) NOT NULL,
    status           VARCHAR(20) NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending','running','paused','completed','cancelled','failed')),
    trigger_source   VARCHAR(50) NOT NULL DEFAULT 'events.impact',
    impact_snapshot  JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at       TIMESTAMPTZ,
    completed_at     TIMESTAMPTZ,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_workflows_incident_id    ON workflows (incident_id);
CREATE INDEX IF NOT EXISTS idx_workflows_correlation_id ON workflows (correlation_id);
CREATE INDEX IF NOT EXISTS idx_workflows_status         ON workflows (status);
CREATE INDEX IF NOT EXISTS idx_workflows_created_at     ON workflows (created_at DESC);

-- ============================================================
-- workflow_steps: the ordered plan of actions within a workflow
-- ============================================================
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS workflow_steps (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id   VARCHAR(80) NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    step_order    INTEGER NOT NULL,
    action_type   VARCHAR(100) NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending','running','completed','failed','skipped')),
    input         JSONB NOT NULL DEFAULT '{}'::jsonb,
    output        JSONB NOT NULL DEFAULT '{}'::jsonb,
    started_at    TIMESTAMPTZ,
    completed_at  TIMESTAMPTZ,

    CONSTRAINT uq_workflow_step_order UNIQUE (workflow_id, step_order)
);

CREATE INDEX IF NOT EXISTS idx_workflow_steps_workflow_id ON workflow_steps (workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_status      ON workflow_steps (status);

-- ============================================================
-- workflow_events: append-only audit trail of state transitions
-- ============================================================
CREATE TABLE IF NOT EXISTS workflow_events (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id   VARCHAR(80) NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    event_type    VARCHAR(50) NOT NULL,
    payload       JSONB NOT NULL DEFAULT '{}'::jsonb,
    occurred_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_workflow_events_workflow_id ON workflow_events (workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflow_events_occurred_at ON workflow_events (occurred_at DESC);

-- Keep updated_at current on every write.
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_workflows_updated_at ON workflows;
CREATE TRIGGER trg_workflows_updated_at
BEFORE UPDATE ON workflows
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

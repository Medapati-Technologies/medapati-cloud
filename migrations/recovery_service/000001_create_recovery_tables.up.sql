-- Recovery owns these tables. The ALTER statements also bring an existing
-- local database created by the former startup schema.sql up to date.
CREATE TABLE IF NOT EXISTS recoveries (
    recovery_id VARCHAR(64) PRIMARY KEY,
    workflow_id VARCHAR(64) NOT NULL,
    incident_id VARCHAR(64) NOT NULL,
    trace_id VARCHAR(64) NOT NULL DEFAULT '',
    correlation_id VARCHAR(64) NOT NULL DEFAULT '',
    action VARCHAR(100) NOT NULL DEFAULT '',
    target VARCHAR(128) NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL,
    attempt INTEGER NOT NULL DEFAULT 1,
    started_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP,
    error TEXT
);
COMMENT ON TABLE recoveries IS 'Stores recovery executions created from workflow plans and their final outcome.';

ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS trace_id VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS correlation_id VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS action VARCHAR(100) NOT NULL DEFAULT '';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS target VARCHAR(128) NOT NULL DEFAULT '';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS attempt INTEGER NOT NULL DEFAULT 1;
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP;
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS error TEXT;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recoveries' AND column_name = 'service_name'
    ) THEN
        EXECUTE 'UPDATE recoveries SET target = service_name WHERE target = '''' AND service_name IS NOT NULL';
        EXECUTE 'ALTER TABLE recoveries DROP COLUMN service_name';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS idx_recoveries_workflow_incident
    ON recoveries (workflow_id, incident_id);
CREATE INDEX IF NOT EXISTS idx_recoveries_started_at
    ON recoveries (started_at DESC);

CREATE TABLE IF NOT EXISTS recovery_steps (
    recovery_id VARCHAR(64) NOT NULL REFERENCES recoveries (recovery_id),
    step_number INTEGER NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL,
    statement TEXT NOT NULL DEFAULT '',
    executed_at TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (recovery_id, step_number)
);
COMMENT ON TABLE recovery_steps IS 'Stores ordered recovery step execution status and confirmation statements.';

ALTER TABLE recovery_steps ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';
ALTER TABLE recovery_steps ADD COLUMN IF NOT EXISTS statement TEXT NOT NULL DEFAULT '';
ALTER TABLE recovery_steps ADD COLUMN IF NOT EXISTS executed_at TIMESTAMP;
ALTER TABLE recovery_steps ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recovery_steps' AND column_name = 'step_name'
    ) THEN
        EXECUTE 'UPDATE recovery_steps SET description = step_name WHERE description = ''''';
        EXECUTE 'ALTER TABLE recovery_steps DROP COLUMN step_name';
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recovery_steps' AND column_name = 'message'
    ) THEN
        EXECUTE 'UPDATE recovery_steps SET statement = message WHERE statement = ''''';
        EXECUTE 'ALTER TABLE recovery_steps DROP COLUMN message';
    END IF;
END $$;

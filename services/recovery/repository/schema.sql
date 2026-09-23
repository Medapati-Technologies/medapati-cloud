CREATE SCHEMA IF NOT EXISTS recovery_service;
SET search_path TO recovery_service, public;

CREATE TABLE IF NOT EXISTS recoveries (
    recovery_id    VARCHAR(64) PRIMARY KEY,
    workflow_id    VARCHAR(64) NOT NULL,
    incident_id    VARCHAR(64) NOT NULL,
    service_name   VARCHAR(128) NOT NULL DEFAULT 'recovery-service',
    trace_id       VARCHAR(64) NOT NULL DEFAULT '',
    correlation_id VARCHAR(64) NOT NULL DEFAULT '',
    action         VARCHAR(100) NOT NULL DEFAULT '',
    target         VARCHAR(128) NOT NULL DEFAULT '',
    status         VARCHAR(30) NOT NULL,
    attempt        INTEGER NOT NULL DEFAULT 1,
    started_at     TIMESTAMP NOT NULL,
    completed_at   TIMESTAMP,
    error          TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_recoveries_workflow_incident
    ON recoveries (workflow_id, incident_id);

CREATE INDEX IF NOT EXISTS idx_recoveries_started_at
    ON recoveries (started_at DESC);

CREATE TABLE IF NOT EXISTS recovery_steps (
    recovery_id    VARCHAR(64) NOT NULL REFERENCES recoveries (recovery_id),
    step_number    INTEGER NOT NULL,
    description    TEXT NOT NULL DEFAULT '',
    status         VARCHAR(30) NOT NULL,
    statement      TEXT NOT NULL DEFAULT '',
    executed_at    TIMESTAMP,
    updated_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (recovery_id, step_number)
);

ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS service_name VARCHAR(128) NOT NULL DEFAULT 'recovery-service';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS trace_id VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS correlation_id VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS action VARCHAR(100) NOT NULL DEFAULT '';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS target VARCHAR(128) NOT NULL DEFAULT '';
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS attempt INTEGER NOT NULL DEFAULT 1;
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP;
ALTER TABLE recoveries ADD COLUMN IF NOT EXISTS error TEXT;

ALTER TABLE recovery_steps ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';
ALTER TABLE recovery_steps ADD COLUMN IF NOT EXISTS statement TEXT NOT NULL DEFAULT '';
ALTER TABLE recovery_steps ADD COLUMN IF NOT EXISTS executed_at TIMESTAMP;
ALTER TABLE recovery_steps ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP;

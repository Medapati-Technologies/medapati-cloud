CREATE TABLE IF NOT EXISTS recoveries (
    recovery_id    VARCHAR(64) PRIMARY KEY,
    workflow_id    VARCHAR(64) NOT NULL,
    incident_id    VARCHAR(64) NOT NULL,

    service_name   VARCHAR(128) NOT NULL DEFAULT '',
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
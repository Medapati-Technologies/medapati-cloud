CREATE TABLE IF NOT EXISTS recoveries (
    recovery_id  VARCHAR(50) PRIMARY KEY,
    workflow_id  VARCHAR(50) NOT NULL,
    incident_id  VARCHAR(50) NOT NULL,
    status       VARCHAR(30) NOT NULL,
    started_at   TIMESTAMP   NOT NULL,
    completed_at TIMESTAMP,
    error        TEXT
);
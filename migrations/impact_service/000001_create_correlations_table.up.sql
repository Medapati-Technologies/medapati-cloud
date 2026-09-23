CREATE TABLE IF NOT EXISTS correlations (
    correlation_id VARCHAR(64) PRIMARY KEY,
    trace_id       VARCHAR(64) NOT NULL,
    rule_name      VARCHAR(128),
    reason         TEXT,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);
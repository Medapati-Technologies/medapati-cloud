CREATE TABLE correlations (
    correlation_id VARCHAR(64) PRIMARY KEY,
    trace_id VARCHAR(64) NOT NULL,
    service  VARCHAR(128) NOT NULL,
    rule_name VARCHAR(128),
    category VARCHAR(128) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
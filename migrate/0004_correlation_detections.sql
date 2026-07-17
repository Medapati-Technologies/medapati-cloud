CREATE TABLE IF NOT EXISTS correlations (
    correlation_id VARCHAR(64) PRIMARY KEY,
    trace_id       VARCHAR(64) NOT NULL,
    rule_name      VARCHAR(128),
    service        VARCHAR(128) NOT NULL,
    category       VARCHAR(128) NOT NULL,
    reason         TEXT,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS correlation_detections (
    id             SERIAL PRIMARY KEY,
    correlation_id VARCHAR(64) NOT NULL REFERENCES correlations(correlation_id) ON DELETE CASCADE,
    detection_id   VARCHAR(64) NOT NULL,
    added_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (correlation_id, detection_id)
);

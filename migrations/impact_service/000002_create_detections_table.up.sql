CREATE TABLE IF NOT EXISTS correlation_detections (
    id             SERIAL PRIMARY KEY,
    correlation_id VARCHAR(64) NOT NULL REFERENCES correlations(correlation_id) ON DELETE CASCADE,
    detection_id   VARCHAR(64) NOT NULL,
    added_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (correlation_id, detection_id)
):
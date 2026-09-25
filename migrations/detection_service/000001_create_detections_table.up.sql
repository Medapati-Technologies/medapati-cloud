CREATE TABLE IF NOT EXISTS detection_records (
    detection_id VARCHAR(100) PRIMARY KEY,
    event_id VARCHAR(100) UNIQUE,
    event_type VARCHAR(50),
    timestamp TIMESTAMPTZ,
    source VARCHAR(100),
    trace_id VARCHAR(100),
    correlation_id VARCHAR(100),
    payload TEXT,
    category VARCHAR(100),
    service VARCHAR(100)
);

CREATE INDEX IF NOT EXISTS idx_detection_records_trace_id ON detection_records(trace_id);
CREATE INDEX IF NOT EXISTS idx_detection_records_category ON detection_records(category);
CREATE INDEX IF NOT EXISTS idx_detection_records_service ON detection_records(service);
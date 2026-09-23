CREATE TABLE IF NOT EXISTS telemetry_service.source_telemetry (
    id INTEGER PRIMARY KEY,
    service VARCHAR(100) NOT NULL,
    cpu_usage DOUBLE PRECISION NOT NULL,
    memory_usage DOUBLE PRECISION NOT NULL,
    response_time DOUBLE PRECISION NOT NULL,
    error_count INTEGER NOT NULL,
    service_status VARCHAR(20) NOT NULL,
    failure_type VARCHAR(100) NOT NULL
);
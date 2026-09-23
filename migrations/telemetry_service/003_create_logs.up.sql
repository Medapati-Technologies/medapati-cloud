CREATE TABLE IF NOT EXISTS telemetry_service.logs (
    id SERIAL PRIMARY KEY,
    service_name VARCHAR(100) NOT NULL,
    log_level VARCHAR(50) NOT NULL,
    message TEXT NOT NULL,
    failure_type VARCHAR(100),
    event_time TIMESTAMP NOT NULL,
    "TraceID" VARCHAR(255)
);

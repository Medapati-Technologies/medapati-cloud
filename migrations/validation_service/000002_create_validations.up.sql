CREATE TABLE IF NOT EXISTS validation_service.validations (
    trace_id        TEXT PRIMARY KEY,
    recovery_id     TEXT NOT NULL,
    incident_id     TEXT NOT NULL,
    service_name    TEXT NOT NULL,
    status          TEXT NOT NULL,
    message         TEXT,
    validated_at    TIMESTAMPTZ NOT NULL,
    initiated_by    TEXT,
    request_id      TEXT
);
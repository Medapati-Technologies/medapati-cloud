CREATE SCHEMA IF NOT EXISTS validation_service;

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
COMMENT ON TABLE validation_service.validations IS 'Stores validation results produced from completed recovery events.';

CREATE INDEX IF NOT EXISTS idx_validations_recovery_id_validated_at
    ON validation_service.validations (recovery_id, validated_at DESC);

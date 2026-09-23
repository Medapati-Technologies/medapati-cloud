CREATE TABLE IF NOT EXISTS resolution_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id VARCHAR(80) NOT NULL UNIQUE,
    event_id VARCHAR(80) NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    trace_id VARCHAR(100),
    incident_id VARCHAR(80) NOT NULL,
    correlation_id VARCHAR(80) NOT NULL,
    workflow_name VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL,
    trigger_source VARCHAR(50) NOT NULL,
    severity VARCHAR(20),
    blast_radius INTEGER,
    impact_summary TEXT,
    detected_at TIMESTAMPTZ,
    recommended_response TEXT,
    expected_outcome TEXT,
    summary TEXT,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_resolution_reports_workflow
        FOREIGN KEY (workflow_id)
        REFERENCES workflows(id)
        ON DELETE CASCADE
);

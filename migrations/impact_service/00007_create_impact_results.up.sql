CREATE TABLE IF NOT EXISTS impact_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id VARCHAR(64) NOT NULL UNIQUE REFERENCES incidents(incident_id) ON DELETE CASCADE,
    failed_service VARCHAR(128) NOT NULL DEFAULT '',
    severity VARCHAR(20) NOT NULL,
    business_impact INT NOT NULL,
    services_affected INT NOT NULL,
    affected_services TEXT NOT NULL DEFAULT '',
    users_affected INT NOT NULL,
    calculated_score FLOAT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

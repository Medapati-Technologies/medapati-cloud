CREATE SCHEMA IF NOT EXISTS impact_service;
SET search_path TO impact_service, public;

CREATE TABLE IF NOT EXISTS incidents (
    incident_id VARCHAR(64) PRIMARY KEY,
    business_impact INT NOT NULL,
    services_affected INT NOT NULL,
    users_affected INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
COMMENT ON TABLE incidents IS 'Stores the incident snapshot used as input to an impact assessment.';

CREATE TABLE IF NOT EXISTS dependency_map (
    service_name VARCHAR(128) NOT NULL,
    dependent_service VARCHAR(128) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (service_name, dependent_service)
);
COMMENT ON TABLE dependency_map IS 'Stores directed service dependencies used to determine affected downstream services.';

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
COMMENT ON TABLE impact_results IS 'Stores the calculated severity and affected-service list for each incident.';
CREATE INDEX IF NOT EXISTS idx_impact_results_created_at ON impact_results (created_at DESC);

ALTER TABLE impact_results ADD COLUMN IF NOT EXISTS affected_services TEXT NOT NULL DEFAULT '';
ALTER TABLE impact_results ADD COLUMN IF NOT EXISTS failed_service VARCHAR(128) NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS incidents (
    incident_id VARCHAR(64) PRIMARY KEY,
    business_impact INT NOT NULL,
    services_affected INT NOT NULL,
    users_affected INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS dependency_map (
    service_name VARCHAR(128) NOT NULL,
    dependent_service VARCHAR(128) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (service_name, dependent_service)
);

CREATE TABLE IF NOT EXISTS impact_results (
    id UUID PRIMARY KEY,
    incident_id VARCHAR(64) NOT NULL UNIQUE,
    severity VARCHAR(20) NOT NULL,
    business_impact INT NOT NULL,
    services_affected INT NOT NULL,
    users_affected INT NOT NULL,
    calculated_score FLOAT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT fk_incident FOREIGN KEY (incident_id) REFERENCES incidents(incident_id) ON DELETE CASCADE
);

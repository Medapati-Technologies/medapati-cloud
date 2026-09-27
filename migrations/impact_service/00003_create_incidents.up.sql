CREATE TABLE IF NOT EXISTS incidents (
    incident_id VARCHAR(64) PRIMARY KEY,
    business_impact INT NOT NULL,
    services_affected INT NOT NULL,
    users_affected INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

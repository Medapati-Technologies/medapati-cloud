
CREATE SCHEMA IF NOT EXISTS impact_service;

CREATE TABLE IF NOT EXISTS impact_service.impact_results (
    incident_id VARCHAR(255) PRIMARY KEY,
    failed_service VARCHAR(255) NOT NULL,
    affected_services TEXT,
    severity VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL
);


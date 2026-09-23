CREATE UNIQUE INDEX IF NOT EXISTS idx_recoveries_workflow_incident
    ON recoveries (workflow_id, incident_id);

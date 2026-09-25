-- UP Migration: Create the incidents table
-- Version: 000001
-- Description: Initial schema for the Incident Service

CREATE TABLE IF NOT EXISTS incidents (
    incident_id VARCHAR(255) PRIMARY KEY,
    trace_id VARCHAR(255) NOT NULL,
    correlation_id VARCHAR(255) NOT NULL,
    state VARCHAR(50) NOT NULL DEFAULT 'OPEN',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    correlation_event JSONB
);

-- Create indexes for frequent query patterns (Section 15, Rule 6: Consider existing data/performance)
CREATE INDEX IF NOT EXISTS idx_incidents_correlation_id ON incidents(correlation_id);
CREATE INDEX IF NOT EXISTS idx_incidents_state ON incidents(state);
CREATE INDEX IF NOT EXISTS idx_incidents_created_at ON incidents(created_at);

-- Add a comment to the table for documentation purposes
COMMENT ON TABLE incidents IS 'Stores the lifecycle state and correlation link for system incidents.';
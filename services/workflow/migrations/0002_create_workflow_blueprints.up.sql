-- 0002_create_workflow_blueprints.up.sql

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS workflow_blueprints (
    blueprint_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    analysis_id UUID NOT NULL,

    recovery_strategy VARCHAR(32) NOT NULL,

    validation_criteria JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_workflow_blueprints_analysis_id
ON workflow_blueprints (analysis_id);

CREATE OR REPLACE FUNCTION set_workflow_blueprints_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_workflow_blueprints_updated_at
ON workflow_blueprints;

CREATE TRIGGER trg_workflow_blueprints_updated_at
BEFORE UPDATE ON workflow_blueprints
FOR EACH ROW
EXECUTE FUNCTION set_workflow_blueprints_updated_at();
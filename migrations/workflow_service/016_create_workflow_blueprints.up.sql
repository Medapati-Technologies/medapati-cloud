CREATE TABLE IF NOT EXISTS workflow_blueprints (
    blueprint_id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id         UUID NOT NULL,
    recovery_strategy   VARCHAR(32) NOT NULL,
    validation_criteria JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

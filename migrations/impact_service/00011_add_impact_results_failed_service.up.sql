ALTER TABLE impact_service.impact_results
    ADD COLUMN IF NOT EXISTS failed_service VARCHAR(128) NOT NULL DEFAULT '';

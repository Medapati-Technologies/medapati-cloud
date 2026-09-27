ALTER TABLE impact_service.impact_results
    ADD COLUMN IF NOT EXISTS affected_services TEXT NOT NULL DEFAULT '';

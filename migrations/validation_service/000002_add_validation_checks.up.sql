ALTER TABLE validation_service.validations
    ADD COLUMN IF NOT EXISTS checks JSONB;

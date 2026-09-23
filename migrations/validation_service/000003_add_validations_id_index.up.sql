CREATE INDEX IF NOT EXISTS idx_validations_recovery_id_validated_at
    ON validation_service.validations (recovery_id, validated_at DESC);

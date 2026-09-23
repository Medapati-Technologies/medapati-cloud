DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recovery_steps' AND column_name = 'message'
    ) THEN
        EXECUTE 'ALTER TABLE recovery_steps ADD COLUMN message TEXT';
    END IF;
    EXECUTE 'UPDATE recovery_steps SET message = statement WHERE message IS NULL AND statement IS NOT NULL';
    EXECUTE 'ALTER TABLE recovery_steps DROP COLUMN IF EXISTS statement';
END $$;

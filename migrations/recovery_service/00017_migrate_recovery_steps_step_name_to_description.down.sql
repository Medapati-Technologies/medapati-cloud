DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recovery_steps' AND column_name = 'step_name'
    ) THEN
        EXECUTE 'ALTER TABLE recovery_steps ADD COLUMN step_name TEXT';
    END IF;
    EXECUTE 'UPDATE recovery_steps SET step_name = description WHERE step_name IS NULL AND description IS NOT NULL';
    EXECUTE 'ALTER TABLE recovery_steps DROP COLUMN IF EXISTS description';
END $$;

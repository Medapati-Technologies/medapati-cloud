DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recovery_steps' AND column_name = 'step_name'
    ) THEN
        EXECUTE 'UPDATE recovery_steps SET description = step_name WHERE description = ''''';
        EXECUTE 'ALTER TABLE recovery_steps DROP COLUMN step_name';
    END IF;
END $$;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recovery_steps' AND column_name = 'message'
    ) THEN
        EXECUTE 'UPDATE recovery_steps SET statement = message WHERE statement = ''''';
        EXECUTE 'ALTER TABLE recovery_steps DROP COLUMN message';
    END IF;
END $$;

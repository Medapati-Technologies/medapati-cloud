DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recoveries' AND column_name = 'service_name'
    ) THEN
        EXECUTE 'ALTER TABLE recoveries ADD COLUMN service_name VARCHAR(128)';
    END IF;
    EXECUTE 'UPDATE recoveries SET service_name = target WHERE service_name IS NULL AND target IS NOT NULL';
    EXECUTE 'ALTER TABLE recoveries DROP COLUMN IF EXISTS target';
END $$;

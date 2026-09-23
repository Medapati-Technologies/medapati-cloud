DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'recoveries' AND column_name = 'service_name'
    ) THEN
        EXECUTE 'UPDATE recoveries SET target = service_name WHERE target = '''' AND service_name IS NOT NULL';
        EXECUTE 'ALTER TABLE recoveries DROP COLUMN service_name';
    END IF;
END $$;

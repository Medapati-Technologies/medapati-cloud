DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_trigger
        WHERE tgname = 'trg_workflows_updated_at'
          AND tgrelid = 'workflows'::regclass
    ) THEN
        CREATE TRIGGER trg_workflows_updated_at
        BEFORE UPDATE ON workflows
        FOR EACH ROW
        EXECUTE FUNCTION set_updated_at();
    END IF;
END;
$$;

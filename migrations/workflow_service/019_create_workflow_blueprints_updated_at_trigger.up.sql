DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_trigger
        WHERE tgname = 'trg_workflow_blueprints_updated_at'
          AND tgrelid = 'workflow_blueprints'::regclass
    ) THEN
        CREATE TRIGGER trg_workflow_blueprints_updated_at
        BEFORE UPDATE ON workflow_blueprints
        FOR EACH ROW
        EXECUTE FUNCTION set_workflow_blueprints_updated_at();
    END IF;
END;
$$;

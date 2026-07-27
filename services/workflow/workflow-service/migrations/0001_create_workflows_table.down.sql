-- 0001_create_workflows_table.down.sql
-- Reverses 0001_create_workflows_table.up.sql.
--
-- NOTE: intentionally does NOT drop the pgcrypto extension --
-- it is a database-wide (not schema-owned) object that other
-- Medapati Cloud services may also depend on for gen_random_uuid().
-- Dropping it here would be a cross-service side effect this
-- migration has no business causing.

DROP TRIGGER IF EXISTS trg_workflows_updated_at ON workflows;
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS workflow_events;
DROP TABLE IF EXISTS workflow_steps;
DROP TABLE IF EXISTS workflows;

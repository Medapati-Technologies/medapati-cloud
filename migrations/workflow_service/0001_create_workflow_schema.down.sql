DROP TRIGGER IF EXISTS trg_workflow_blueprints_updated_at ON workflow_blueprints;
DROP TRIGGER IF EXISTS trg_workflows_updated_at ON workflows;
DROP FUNCTION IF EXISTS set_workflow_updated_at();
DROP TABLE IF EXISTS resolution_report_steps;
DROP TABLE IF EXISTS resolution_reports;
DROP TABLE IF EXISTS workflow_blueprints;
DROP TABLE IF EXISTS workflow_events;
DROP TABLE IF EXISTS workflow_steps;
DROP TABLE IF EXISTS workflows;

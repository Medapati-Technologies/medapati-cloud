CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE workflows (
    id VARCHAR(80) PRIMARY KEY,
    event_id VARCHAR(80),
    event_type VARCHAR(100),
    trace_id VARCHAR(100),
    incident_id VARCHAR(80) NOT NULL,
    correlation_id VARCHAR(80) NOT NULL,
    name VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending','running','paused','completed','cancelled','failed')),
    trigger_source VARCHAR(50) NOT NULL DEFAULT 'impact.assessed',
    impact_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    resolution_report JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
COMMENT ON TABLE workflows IS 'One workflow lifecycle per incident impact event, including trace, correlation, status, and the original impact snapshot.';
CREATE UNIQUE INDEX uq_workflows_event_id ON workflows (event_id) WHERE event_id IS NOT NULL;
CREATE INDEX idx_workflows_incident_id ON workflows (incident_id);
CREATE INDEX idx_workflows_correlation_id ON workflows (correlation_id);
CREATE INDEX idx_workflows_status ON workflows (status);

CREATE TABLE workflow_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id VARCHAR(80) NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    step_order INTEGER NOT NULL,
    action_type VARCHAR(100) NOT NULL,
    description TEXT,
    target JSONB,
    reason TEXT,
    expected_result TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending','running','completed','failed','skipped')),
    input JSONB NOT NULL DEFAULT '{}'::jsonb,
    output JSONB NOT NULL DEFAULT '{}'::jsonb,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    CONSTRAINT uq_workflow_step_order UNIQUE (workflow_id, step_order)
);
COMMENT ON TABLE workflow_steps IS 'Ordered recovery actions generated for a workflow and their execution status and result.';
CREATE INDEX idx_workflow_steps_workflow_id ON workflow_steps (workflow_id);

CREATE TABLE workflow_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id VARCHAR(80) NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    event_type VARCHAR(50) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
COMMENT ON TABLE workflow_events IS 'Append-only audit history of workflow creation and state transitions.';
CREATE INDEX idx_workflow_events_workflow_id ON workflow_events (workflow_id);

CREATE TABLE workflow_blueprints (
    blueprint_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id UUID NOT NULL,
    recovery_strategy VARCHAR(32) NOT NULL,
    validation_criteria JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
COMMENT ON TABLE workflow_blueprints IS 'Recovery strategy selected from an impact analysis, with criteria linking it to the generated workflow and incident.';
CREATE UNIQUE INDEX uq_workflow_blueprints_analysis_id ON workflow_blueprints (analysis_id);

CREATE TABLE resolution_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id VARCHAR(80) NOT NULL UNIQUE REFERENCES workflows(id) ON DELETE CASCADE,
    event_id VARCHAR(80) NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    trace_id VARCHAR(100),
    incident_id VARCHAR(80) NOT NULL,
    correlation_id VARCHAR(80) NOT NULL,
    workflow_name VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL,
    trigger_source VARCHAR(50) NOT NULL,
    severity VARCHAR(20),
    blast_radius INTEGER,
    impact_summary TEXT,
    detected_at TIMESTAMPTZ,
    recommended_response TEXT,
    expected_outcome TEXT,
    summary TEXT,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
COMMENT ON TABLE resolution_reports IS 'Final workflow resolution summary tying the incoming impact event to the persisted recovery plan.';
CREATE INDEX idx_resolution_reports_incident_id ON resolution_reports (incident_id);

CREATE TABLE resolution_report_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_id UUID NOT NULL REFERENCES resolution_reports(id) ON DELETE CASCADE,
    step_order INTEGER NOT NULL,
    action VARCHAR(100) NOT NULL,
    description TEXT,
    target VARCHAR(255),
    reason TEXT,
    expected_result TEXT,
    status VARCHAR(20) NOT NULL,
    CONSTRAINT uq_resolution_report_steps_order UNIQUE (report_id, step_order)
);
COMMENT ON TABLE resolution_report_steps IS 'Ordered human-readable recovery actions belonging to a persisted resolution report.';
CREATE INDEX idx_resolution_report_steps_report_id ON resolution_report_steps (report_id);

CREATE OR REPLACE FUNCTION set_workflow_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_workflows_updated_at
BEFORE UPDATE ON workflows
FOR EACH ROW EXECUTE FUNCTION set_workflow_updated_at();

CREATE TRIGGER trg_workflow_blueprints_updated_at
BEFORE UPDATE ON workflow_blueprints
FOR EACH ROW EXECUTE FUNCTION set_workflow_updated_at();

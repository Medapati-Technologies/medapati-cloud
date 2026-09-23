CREATE INDEX IF NOT EXISTS idx_workflow_events_occurred_at
ON workflow_events (occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_impact_results_created_at
ON impact_service.impact_results (created_at DESC);

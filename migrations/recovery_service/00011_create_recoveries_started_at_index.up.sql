CREATE INDEX IF NOT EXISTS idx_recoveries_started_at
    ON recoveries (started_at DESC);

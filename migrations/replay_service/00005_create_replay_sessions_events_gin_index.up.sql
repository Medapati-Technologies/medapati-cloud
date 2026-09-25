CREATE INDEX IF NOT EXISTS idx_replay_sessions_events_gin
ON replay_sessions USING GIN (events);

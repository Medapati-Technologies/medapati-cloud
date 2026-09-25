CREATE INDEX IF NOT EXISTS idx_replay_sessions_last_event
ON replay_sessions (last_event_timestamp);

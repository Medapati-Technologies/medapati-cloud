-- Demo/test seed: 5 replay events across 2 trace IDs.
-- Runs automatically on a fresh database so the Replay API has data to serve.
-- Safe to delete this file once real services publish to events.replay.
INSERT INTO replay_sessions
    (trace_id, correlation_id, status, events, event_count, started_at, last_event_timestamp, source_teams)
VALUES
(
    'trace-a-1001', 'corr-a-77', 'RUNNING',
    '[
      {"event_id":"a-1","event_type":"TelemetryCreated","timestamp":"2026-08-24T10:00:00Z","source":"telemetry-service","trace_id":"trace-a-1001","version":"v1"},
      {"event_id":"a-2","event_type":"DetectionCreated","timestamp":"2026-08-24T10:05:00Z","source":"detection-service","trace_id":"trace-a-1001","version":"v1"},
      {"event_id":"a-3","event_type":"IncidentCreated","timestamp":"2026-08-24T10:15:00Z","source":"incident-service","trace_id":"trace-a-1001","correlation_id":"corr-a-77","version":"v1"}
    ]'::jsonb,
    3,
    '2026-08-24T10:00:00Z', '2026-08-24T10:15:00Z',
    ARRAY['telemetry-service','detection-service','incident-service']::text[]
),
(
    'trace-b-2002', 'corr-b-88', 'RUNNING',
    '[
      {"event_id":"b-1","event_type":"TelemetryCreated","timestamp":"2026-08-24T10:02:00Z","source":"telemetry-service","trace_id":"trace-b-2002","version":"v1"},
      {"event_id":"b-2","event_type":"RecoveryCompleted","timestamp":"2026-08-24T10:09:00Z","source":"recovery-service","trace_id":"trace-b-2002","correlation_id":"corr-b-88","version":"v1"}
    ]'::jsonb,
    2,
    '2026-08-24T10:02:00Z', '2026-08-24T10:09:00Z',
    ARRAY['telemetry-service','recovery-service']::text[]
)
ON CONFLICT (trace_id) DO NOTHING;

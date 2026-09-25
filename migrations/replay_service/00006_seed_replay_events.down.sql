DELETE FROM replay_sessions
WHERE trace_id IN (
    'trace-a-1001',
    'trace-b-2002'
);
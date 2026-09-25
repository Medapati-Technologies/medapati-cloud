ALTER TABLE workflows
    DROP COLUMN IF EXISTS event_id,
    DROP COLUMN IF EXISTS event_type,
    DROP COLUMN IF EXISTS trace_id;

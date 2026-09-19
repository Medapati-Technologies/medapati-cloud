CREATE TABLE IF NOT EXISTS simulation_profiles (
    profile_id       TEXT PRIMARY KEY,
    name              TEXT NOT NULL,
    description      TEXT,
    catalog_id       TEXT NOT NULL,
    param_overrides  JSONB,
    repeat_count     INT DEFAULT 0,
    repeat_interval  INT DEFAULT 0,
    tags             JSONB,
    created_by       TEXT,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS scenario_plans (
    plan_id          TEXT PRIMARY KEY,
    profile_id       TEXT NOT NULL,
    catalog_id       TEXT NOT NULL,
    name             TEXT NOT NULL,
    category         TEXT NOT NULL,
    subcategory      TEXT,
    severity         TEXT NOT NULL,
    final_params     JSONB,
    repeat_count     INT DEFAULT 0,
    repeat_interval  INT DEFAULT 0,
    status           TEXT NOT NULL,
    generated_by     TEXT,
    generated_at     TIMESTAMPTZ NOT NULL
);

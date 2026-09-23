CREATE TABLE IF NOT EXISTS recovery_steps (
    recovery_id VARCHAR(64) NOT NULL REFERENCES recoveries (recovery_id),
    step_number INTEGER NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL,
    statement TEXT NOT NULL DEFAULT '',
    executed_at TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (recovery_id, step_number)
);

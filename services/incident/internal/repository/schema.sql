CREATE TABLE IF NOT EXISTS incidents (
    id          VARCHAR(50)  PRIMARY KEY,
    severity    VARCHAR(20)  NOT NULL,
    status      VARCHAR(30)  NOT NULL DEFAULT 'open',
    source      VARCHAR(100) NOT NULL,
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);


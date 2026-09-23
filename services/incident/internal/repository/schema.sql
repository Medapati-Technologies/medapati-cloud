CREATE SCHEMA IF NOT EXISTS incident_service;
SET search_path TO incident_service, public;

CREATE TABLE IF NOT EXISTS incidents (
    id          VARCHAR(50)  PRIMARY KEY,
    severity    VARCHAR(20)  NOT NULL DEFAULT 'low',
    status      VARCHAR(30)  NOT NULL DEFAULT 'open',
    source      VARCHAR(100) NOT NULL DEFAULT 'system',
    title       VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

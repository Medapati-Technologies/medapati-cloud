CREATE SCHEMA IF NOT EXISTS telemetry_service;
CREATE TABLE IF NOT EXISTS telemetry_service.telemetry (
    "TraceID" VARCHAR(255) NOT NULL,
    "EventID" VARCHAR(255) PRIMARY KEY,
    "EventType" VARCHAR(100) NOT NULL,
    "Source" VARCHAR(100) NOT NULL,
    "CorrelationID" VARCHAR(255),
    "Timestamp" TIMESTAMP NOT NULL,
    "FailureType" VARCHAR(100),
    "Service" VARCHAR(100),
    "CPUUsage" DOUBLE PRECISION,
    "MemoryUsage" DOUBLE PRECISION,
    "ResponseTime" DOUBLE PRECISION,
    "ErrorCount" INTEGER,
    "ServiceStatus" VARCHAR(20)
);
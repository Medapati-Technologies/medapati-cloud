CREATE TABLE IF NOT EXISTS dependency_map (
    service_name VARCHAR(128) NOT NULL,
    dependent_service VARCHAR(128) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (service_name, dependent_service)
);

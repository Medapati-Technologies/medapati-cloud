CREATE TABLE IF NOT EXISTS resolution_report_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_id UUID NOT NULL,
    step_order INTEGER NOT NULL,
    action VARCHAR(100) NOT NULL,
    description TEXT,
    target VARCHAR(255),
    reason TEXT,
    expected_result TEXT,
    status VARCHAR(20) NOT NULL,

    CONSTRAINT fk_resolution_report_steps_report
        FOREIGN KEY (report_id)
        REFERENCES resolution_reports(id)
        ON DELETE CASCADE,

    CONSTRAINT uq_resolution_report_steps_order
        UNIQUE (report_id, step_order)
);

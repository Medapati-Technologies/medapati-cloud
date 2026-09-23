ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS resolution_report JSONB;
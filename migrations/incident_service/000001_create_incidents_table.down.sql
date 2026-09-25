-- DOWN Migration: Reverse the creation of the incidents table
-- Version: 000001
-- Description: Drop the incidents table and its indexes

-- Drop indexes first (good practice, though DROP TABLE CASCADE handles it in Postgres)
DROP INDEX IF EXISTS idx_incidents_correlation_id;
DROP INDEX IF EXISTS idx_incidents_state;
DROP INDEX IF EXISTS idx_incidents_created_at;

-- Drop the table
DROP TABLE IF EXISTS incidents;
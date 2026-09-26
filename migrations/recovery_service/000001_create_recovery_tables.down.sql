-- Destructive rollback: removes Recovery's records and step history.
DROP TABLE IF EXISTS recovery_steps;
DROP TABLE IF EXISTS recoveries;

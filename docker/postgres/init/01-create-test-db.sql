-- Runs once, when the Postgres volume is first created.
-- The integration tests truncate tables, so they get their own database.
CREATE DATABASE expenses_test OWNER expenses;

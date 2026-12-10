-- Runs once, when the Postgres volume is first created.
-- The front-end E2E suite (Playwright) starts a real core against this database and creates
-- users in it, so it must not share the development or the integration-test database.
CREATE DATABASE expenses_e2e OWNER expenses;

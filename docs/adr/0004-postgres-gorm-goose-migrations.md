# 0004. PostgreSQL with GORM as a mapper and goose SQL migrations

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
The schema needs CHECK constraints, partial unique indexes and seeds, and must be reviewable
and reproducible.

## Decision
PostgreSQL. GORM only maps models (with their own structs, no GORM tags in the domain). The
schema comes only from goose SQL migrations embedded in the binary and run at startup — never
AutoMigrate. `TestModelsMatchSchema` checks every model against the migrated tables.

## Alternatives considered
- GORM AutoMigrate — can't express the constraints, isn't reviewable or replayable.
- MongoDB (an early dependency) — the data is relational and needs transactions.

## Consequences
Every schema change is a new numbered migration. Models must be added to `Models()`.

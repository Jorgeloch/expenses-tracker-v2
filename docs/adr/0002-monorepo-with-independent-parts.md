# 0002. Monorepo with independent parts

- **Status:** Accepted
- **Date:** 2026-05-01

## Context
A personal expenses tracker (Brazilian context: BRL, credit-card bills) needs an API, a web
front-end and a statement (PDF) parser, each in the best-suited language.

## Decision
One repository with three independent parts and no root build: `core/` (Go API), `front/`
(web app) and `scripts/faturas/` (Python statement parser). The root `docker-compose.yaml`
only runs Postgres for core.

## Alternatives considered
- Separate repositories — more overhead for a one-person project; contracts drift.
- One language for everything — Python's PDF tooling and Go's API ergonomics both lost.

## Consequences
Each part has its own toolchain and tests. Cross-part contracts are explicit: the CSV contract
(0010) and the OpenAPI doc (0012).

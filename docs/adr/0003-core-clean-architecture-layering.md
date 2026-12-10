# 0003. Core layered with DDD and clean architecture

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
The core has real business rules (installments, recurrence, projection, reconciliation) that
must be testable without a database or HTTP.

## Decision
`internal/` is split into `domain` (entities, value objects, pure services, repository
interfaces, no framework imports) → `application` (use cases, one per file, ports, DTOs in
`<module>/dto/`) → `infrastructure` (GORM, auth, queue, parser adapters) and `presentation`
(Gin, versioned). Dependencies point inward. Use cases return DTOs, never entities. Tests live
in `core/tests/`, mirroring `internal/`, testing through exported APIs, with in-memory fakes in
`tests/internal/testsupport`.

## Alternatives considered
- Handler → model → DB (flat MVC) — business rules leak into handlers and become hard to test.
- Tests next to the code — allowed testing unexported details; the mirror keeps tests on the
  public API.

## Consequences
More files and mapping code; every repository change needs a fake. In exchange, domain and use
cases are tested in milliseconds and the HTTP/DB layers can change independently.

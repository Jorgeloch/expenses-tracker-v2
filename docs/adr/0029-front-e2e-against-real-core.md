# 0029. Front E2E tests run against a real core and Postgres in their own database

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
Playwright specs (ADR 0017) must prove the screens work end to end. With the BFF (ADR 0026)
the browser only talks to the Next.js server, which calls core server-side, so Playwright's
browser-level request mocking can't fake core; a mocked API would mean writing and
maintaining a fake core. Core already runs locally against the compose Postgres and migrates
itself on startup.

## Decision
- Playwright's `webServer` starts **core** (`go run ./cmd/api` from `core/`, port 8081,
  database `expenses_e2e`, a fixed test `JWT_SECRET`, docs off) and the **production build**
  of the front (`next start`, port 3100, `CORE_API_URL=http://localhost:8081`), and waits for
  `/healthz` and the front's root.
- `expenses_e2e` is created by the compose Postgres init (a new script next to the
  `expenses_test` one); existing volumes create it once with `createdb`.
- Specs never reset the database: each test registers its own user with a unique email
  (`e2e-<uuid>@example.test`), so tests are independent and can run in parallel. Users never
  see each other's data (ADR 0006), so leftovers don't interfere.
- Specs may call core directly (Playwright `request` on port 8081) to arrange state that the
  UI doesn't offer yet, never to assert UI behavior.

## Alternatives considered
- **Mocked API** (a fake core, or MSW in the Next.js server) — fast and hermetic, but a second
  implementation of the contract to maintain, and it hides real integration bugs (envelope,
  cookies, SSE through the proxy).
- **Reusing `expenses_test`** — the Go integration tests truncate it, so running both at once
  breaks both.
- **Reusing the dev database** — pollutes the user's data with test accounts.

## Consequences
- E2E needs Docker Postgres and the Go toolchain; the first run compiles core.
- `expenses_e2e` grows with test users; dropping and recreating it is always safe.
- The same setup later covers the import flow (it needs the Python parser, `FATURAS_DIR`) with
  synthetic PDFs only — never the real statements in `scripts/faturas/examples/`.

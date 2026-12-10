# 0034. In-memory rate limiting of the auth routes, per IP and per email

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
The security review (plan `nextjs-front.md`, finding S5) found no limit on `POST /auth/login`
and `POST /auth/register`: passwords can be brute-forced and every attempt costs an Argon2id
hash (CPU exhaustion). `POST /auth/refresh` (ADR 0031) is public too. The user asked for rate
limiting in this phase: in memory, consistent with the single-instance BFF (ADR 0026), per IP
and per email for login, per IP for register, 429 with the envelope and `Retry-After`, limits
from env. Core sits behind the BFF (ADR 0032), so every request reaches core from the BFF's
address unless the client IP is forwarded.

## Decision
- **Where each piece lives** (ADR 0003 layering):
  - Port `application.AttemptLimiter` — `Check(key) (retryAfter, allowed)` (doesn't count) and
    `Record(key)`.
  - Adapter `infrastructure/ratelimit.FixedWindow` — fixed window per key, in memory,
    mutex-guarded, injectable clock, bounded by `MaxKeys` (expired windows swept first, then the
    oldest dropped), so an attacker cycling emails can't grow memory without bound.
  - Per-IP limits: presentation middleware `shared.RateLimitByIP(limiter, scope)` keyed by
    `c.ClientIP()`, mounted on login, register and refresh; every attempt counts. Logout isn't
    limited.
  - Per-email limit: inside `LoginUser` (it alone knows the normalized email and whether the
    attempt failed) through an optional `EmailAttempts` limiter (nil = unlimited). It checks
    before hashing and records only failures (unknown email included, so the limit is no
    account oracle).
- **Error**: `domainerr.ErrTooManyRequests`, carried by `domainerr.TooManyRequests(retryAfter)`;
  `shared.RespondError` answers **429** with the envelope (`code: too_many_requests`) and
  `Retry-After` in whole seconds, rounded up.
- **Defaults** (env `N/duration`, `0` disables): login per IP `20/15m`, login per email
  `5/15m` (failures), register per IP `5/1h`, refresh per IP `120/15m`.
- **Client IP**: core always calls Gin's `SetTrustedProxies` with `TRUSTED_PROXIES` (default
  empty = trust no one; Gin's own default trusts everyone, which would let clients forge
  `X-Forwarded-For`). The local setup trusts `127.0.0.1,::1` (the BFF). The BFF forwards the
  client address as `X-Forwarded-For`, taken from the right-most entry its own server or
  fronting proxy appended — never one the browser wrote.
- **Tests and E2E**: the limiter is tested with a fake clock; `testsupport` leaves the limiters
  nil so existing HTTP tests are unaffected; E2E runs core with very high limits (every test
  registers from 127.0.0.1) and the 429 path is covered by unit/HTTP tests and the tester's
  smoke test.

## Alternatives considered
- **Limiting in the BFF only** — core would stay open to anything that reaches it directly,
  and the BFF doesn't know whether a login failed per email without parsing core's answers.
- **Redis or Postgres-backed counters** — survive restarts and scale out, but add
  infrastructure the single-instance setup doesn't need.
- **Token bucket / sliding log** — smoother, but fixed windows are enough for auth throttling
  and simpler to test.
- **Account lockout until reset** — turns the limit into a denial-of-service tool against any
  known email; a time-boxed window bounds that.
- **Per-email limit as middleware** — would need to parse the body in presentation and
  duplicate email normalization.

## Consequences
- Counters reset on restart and are per process: a second core instance needs a shared store
  (new ADR).
- An attacker who knows an email can delay that user's login for one window; accepted and
  bounded.
- `TRUSTED_PROXIES` must be set correctly wherever core runs behind something; misconfigured, it
  either groups every user into one bucket or lets clients choose their bucket.
- New env variables, a 429 error code in the contract, and `@Failure 429` on the three routes.

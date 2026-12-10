# Plan: Next.js front end — roadmap, phase F1 (foundation, auth, shell), refresh tokens and security hardening in core

Branch `feature/nextjs-front`, from `origin/main` (core phases 1–4 and LGPD erasure done).
Front-end (`front/`) plus back-end work in `core/` (refresh tokens, security hardening, rate
limiting) and `docker/` (e2e database). Status: **Approved by the user (2026-12-09, "Approve,
start building")**, with every question answered (sections 2.2 and 2.3). ADRs
[0026](../adr/0026-front-bff-session-cookie-and-core-proxy.md),
[0027](../adr/0027-front-api-types-generated-from-openapi.md),
[0028](../adr/0028-front-pt-br-ui-and-locale-safe-formatting.md),
[0029](../adr/0029-front-e2e-against-real-core.md),
[0030](../adr/0030-front-mobile-first-and-wcag-aa.md),
[0031](../adr/0031-short-access-tokens-and-rotating-refresh-tokens.md),
[0032](../adr/0032-web-security-no-cors-csrf-defense-and-security-headers.md),
[0033](../adr/0033-front-forms-react-hook-form-and-zod.md) and
[0034](../adr/0034-in-memory-rate-limiting-of-auth-routes.md) are Accepted, as is ADR
[0017](../adr/0017-nextjs-heroui-mvvm-front-end.md) (stack).

## 1. Context

`front/` is an untracked, unmodified Angular 21 CLI scaffold with no routes. ADR 0017 replaces
it with Next.js (App Router) + HeroUI v3 + MVVM/clean architecture. Core's API is complete
(38 paths under `/api/v1`, envelope, pagination, JWT bearer auth, an SSE stream), but nothing
consumes it, and its sessions are a single 24 h JWT with no logout.

The UI ships in phases, each working and tested on its own. This plan fixes the
cross-cutting architecture (BFF and sessions, refresh tokens, typing, i18n, forms,
formatting, mobile/a11y, web security, testing), reviews core's security, and details
**phase F1**: foundation, registration, login, logout, the route guard, transparent session
refresh and expiry, and the app shell with a placeholder home.

Intended outcome:
- **Core**: short-lived access tokens with rotating, revocable refresh tokens
  (`/auth/refresh`, `/auth/logout`), covered by the LGPD erasure and purge; security headers,
  JSON content-type and body-size checks; OpenAPI regenerated; all suites green.
- **Front F1**: `pnpm dev` serves a pt-BR (next-intl), mobile-first, accessible app with light
  and dark themes where a user registers or logs in, lands on a home page inside the shell,
  stays logged in across reloads and token expiry, and logs out for real; no token ever
  reaches page scripts; CSRF and CSP in place; unit, component and Playwright (mobile +
  desktop, axe) suites pass against a real core.

Versions checked on 2026-12-09: Next.js 16.x (16.3 the latest I could confirm; `middleware.ts`
is now `proxy.ts`, Node runtime, Node ≥ 20.9 — local Node is 24), React 19.2, HeroUI v3 (stable
since March 2026, 3.2.x, no provider, CSS-first theming on Tailwind v4), next-intl 4,
react-hook-form 7 with `@hookform/resolvers` 5 (supports zod 4), TypeScript 5.9, pnpm 10.33.
The developer installs the latest stable of each and pins the lockfile.

## 2. Decisions

### 2.1 Decided (follow from ADR 0017, the directives and the agent file)

- **Feature folders, four layers each** (the `nextjs-mvvm-clean-architecture` skill):
  `domain` (entities, value types, zod schemas, repository interfaces), `application` (one
  use case per file), `infrastructure` (API calls, response schemas, mappers, repository
  implementations), `presentation` (ViewModel hooks with React Query and react-hook-form,
  Zustand UI stores, dumb Views). Composition root in `src/shared/di/`. Routes in `src/app/`
  are thin.
- **Tests mirror `src/` in `front/tests/`**, one test file per source file (same convention as
  `core/tests`); Playwright specs in `front/e2e/`.
- **Session state is the React Query `['me']` cache**: the browser has no token to keep
  (ADR 0026). Zustand holds only UI state (e.g. the "Mais" sheet open).
- **Server state**: React Query with `retry` off for 4xx, `staleTime` 30 s; a global
  `QueryCache`/`MutationCache` `onError` handles `SessionExpiredError` (clear the cache, go to
  `/login?reason=expired`).
- **`?next=` redirects** only accept a same-origin path (`/` followed by anything but `/` or
  `\`), otherwise `/`.
- **Theme**: HeroUI's default palette; light and dark follow the system, with a toggle in the
  account menu (`next-themes`, class strategy, nonce from the CSP). No ADR: a presentation
  choice inside ADR 0017/0030.

### 2.2 Questions — resolved (user, 2026-12-09)

- **Q1 → (a)** Next.js BFF: tokens in `httpOnly` `SameSite=Lax` cookies, same-origin proxy
  `/bff/core/*` (ADR 0026).
- **Q2 → generated API types** (`swagger2openapi` → `openapi-typescript`, committed, drift
  test) (ADR 0027). My addition, since zod is now in: responses are **parsed with zod** at the
  infrastructure boundary instead of handwritten presence checks — it fits, because core's
  doc marks every response field optional and the mappers needed those checks anyway.
- **Q3 → changed: pt-BR with i18n now, via next-intl**, pt-BR the only locale, no locale
  routing, structure ready for more (ADR 0028 revised).
- **Q4 → light + dark following the system, with a toggle** (`next-themes`), HeroUI default
  palette.
- **Q5 → E2E against a real core + Postgres** (`expenses_e2e`) (ADR 0029). The DB init
  script and compose/CLAUDE.md notes go to the back-end developer (assignment confirmed by
  the main session).
- **Q6 → delete the Angular scaffold outright, including `front/src/app/app.spec.ts`** — the
  user explicitly approved deleting that test.
- **Q7 → changed: react-hook-form + zod** (ADR 0033).
- **Q8 → bottom navigation bar on phones with a "Mais" entry**, sidebar from `lg` (ADR 0030).
- **Q9 → generic pt-BR message (next-intl) for server 422s**; revisit at F3.
- **Q10 → changed: add refresh tokens** in core (ADR 0031, section 4), before or in parallel
  with F1.
- **Q11 → dependencies approved** (final list in section 6.0).
- **Q12 → roadmap order as proposed.**
- **New request → security review of core** (CORS need, SQL injection, CSRF, XSS): section 5,
  ADR 0032.

### 2.3 Final decisions — resolved (user, 2026-12-09)

- **D1 → approved, both and nothing else** (directive 3). (a)
  `tests/internal/infrastructure/persistence/account_data_repository_test.go`: new
  `refresh_tokens` entries in the `ownedRows` and `scrubbed` maps (lines 26 and 43) and a
  refresh-token row in `seedAccount` (line 87), assertions kept; (b) the mechanical
  `Tokens` → `Sessions` field change where tests build `user.LoginUser{…}` /
  `user.RegisterUser{…}`, assertions kept. **Any other change to an existing test still needs
  approval** — the rate limiter is designed so it needs none (section 4.5).
- **D2 → changed: rate limiting is in this phase (C1)**, in memory, per IP and per email
  (ADR 0034, section 4.5).
- **D3 → Swagger UI off by default**, on in `.env.example` (S6 is in C1 with S1–S3).
- **D4 → changed: access 15 min, refresh 1 day idle, 7 days absolute**, all env-configurable
  (ADR 0031).

## 3. Roadmap

| Phase | Scope | Core routes |
|---|---|---|
| **C1** (core, in parallel with F1) | Refresh tokens, logout, rate limiting of the auth routes; security hardening S1–S3, S6 | `/auth/*` |
| **F1** | Foundation (tooling, theme, i18n, BFF with refresh/CSRF/CSP, HTTP client, value objects, forms base, shell, a11y base), register, login, logout, guard, session expiry, placeholder home | `/auth/*`, `GET /me` |
| F2 | Bank accounts and cards: list, create, edit, delete; banks select. Introduces the responsive paged list, confirm dialog, pagination. Detailed plan: [front-f2-accounts-cards.md](front-f2-accounts-cards.md) | `/banks`, `/bank-accounts*`, `/cards/*` |
| F3 | Expenses: cash/credit, installments, refunds; list with filters; detail with installments; delete. Revisit Q9 (field-level 422s) | `/expenses*` |
| F4 | Incomes and recurring expenses: series, occurrences, overrides (set/skip/clear), edit from a date, stop | `/incomes*`, `/recurring-expenses*` |
| F5 | Projection dashboard (home becomes it): months PAST/CURRENT/FUTURE, breakdown, month detail | `/projection*` |
| F6 | Invoice import: upload, live progress (SSE through the proxy, `fetch` streaming, live region), preview, confirm, history | `/bank-accounts/:id/invoices`, `/imports*` |
| F7 | Tags and tag rules: tag CRUD, person shares, item tag editor (retrofitted into F3/F4/F6), rules editor, apply, `?tags=` filters | `/tags*`, `/tag-rules*`, `*/tags` |
| F8 | Receivables and the per-tag report | `/receivables*`, `/reports/tags` |
| F9 | Account: profile (name), delete account with confirmation (LGPD; the BFF deletes the cookies on 204) | `PATCH/DELETE /me` |

## 4. Core: refresh tokens (ADR 0031) and rate limiting (ADR 0034) — back-end developer

### 4.1 Contract (additive; OpenAPI regenerated)

| Route | Auth | Request | Success | Errors |
|---|---|---|---|---|
| `POST /auth/register` | public | unchanged | 201 `RegisterResponse` + `refreshToken`, `expiresAt`, `refreshExpiresAt` | unchanged + 413, 415, **429** |
| `POST /auth/login` | public | unchanged | 200 `LoginResponse` + the same three fields | unchanged + 413, 415, **429** |
| `POST /auth/refresh` | public | `RefreshRequest {refreshToken}` (required) | 200 `RefreshResponse {token, expiresAt, refreshToken, refreshExpiresAt}` | 400 malformed, 401 invalid/expired/used/revoked/deleted account (one message), 413, 415, **429** |
| `POST /auth/logout` | public | `LogoutRequest {refreshToken}` (required) | 204 (also for unknown or revoked tokens) | 400 malformed, 413, 415 |

429 is the error envelope with `data: {code: "too_many_requests"}` and a `Retry-After` header
in whole seconds (rounded up).

`expiresAt`/`refreshExpiresAt` are RFC 3339 UTC strings. DTOs (one per file, `user/dto/`):
`RefreshSessionRequestDTO` (`//@name RefreshRequest`), `RefreshSessionResponseDTO`
(`RefreshResponse`), `LogoutUserRequestDTO` (`LogoutRequest`); `LoginUserResponseDTO` and
`RegisterUserResponseDTO` gain the three fields. Docs: two methods on `UserController`
(`docs/v1/user_controller.go`) with `@Tags auth`, no `@Security`.

### 4.2 Domain
- `entity.RefreshToken` (`domain/entity/refresh_token.go`): `ID`, `UserID`, `FamilyID`,
  `TokenHash`, `ExpiresAt`, `FamilyExpiresAt`, `UsedAt *time.Time`, `RevokedAt *time.Time`.
  `NewRefreshToken(user, family, hash, now, idleTTL, familyExpiresAt)` sets `ExpiresAt =
  min(now+idleTTL, familyExpiresAt)`; `Usable(now) bool`; `MarkUsed(now)`; `WasPresented()`
  (used or revoked → reuse).
- `repository.IRefreshTokenRepository` (`domain/repository/refresh_token_repository.go`):
  `Create(ctx, t)`, `FindByHashForUpdate(ctx, hash)` (finds revoked/used/soft-deleted rows
  too), `Update(ctx, t)`, `RevokeFamily(ctx, familyID, now)`. Not user-scoped by argument
  because the caller is unauthenticated; the hash is the capability (documented exception to
  "every method scoped to the user", like `FindByEmail`).

### 4.3 Application
- Port `application.RefreshTokens` (`refresh_tokens.go`): `New() (plain, hash string, err)`,
  `Hash(plain) string`.
- Non-module shared package `application/authsession` (like `tagging`, `history`):
  `Issuer{Tokens TokenIssuer, Refresh RefreshTokens, Repo IRefreshTokenRepository, Clock,
  AccessTTL, IdleTTL, MaxTTL}` with `Start(ctx, userID) (SessionDTO, error)` (new family) and
  `Rotate(ctx, plain) (SessionDTO, error)`. `SessionDTO` in `application/dto/session_dto.go`
  (global DTO: belongs to no entity).
- `user.LoginUser` and `user.RegisterUser`: `Tokens` field replaced by `Sessions
  authsession.Issuer` (D1b); response gains the fields.
- New use cases: `user/refresh_session.go` (`RefreshSession`: in `TxManager`, find for update
  → unknown → 401; `WasPresented` → `RevokeFamily` committed, then 401; not `Usable` → 401;
  user not active (`CheckActiveUser` logic) → 401; else `MarkUsed` + successor in the same
  family), `user/logout_user.go` (`LogoutUser`: find → revoke family; unknown → nil). Both put
  `actor.WithUser(ctx, token.UserID)` in the context before writing (audit columns).
- Reuse revocation must commit although the call fails: the use case runs the revocation in
  its own transaction and returns `ErrUnauthorized` after it.

### 4.4 Infrastructure
- `auth.OpaqueTokens` (`infrastructure/auth/opaque_tokens.go`): 32 bytes from `crypto/rand`,
  `base64.RawURLEncoding`; hash = hex SHA-256.
- Migration `00008_create_refresh_tokens.sql`: table as in ADR 0031, FK `user_id → users`,
  **plain unique index on `token_hash`** (not partial: reuse detection must find revoked
  rows; documented exception to the partial-index rule), indexes on `family_id` and
  `user_id`, audit columns. Model `refreshTokenModel` (embeds `AuditModel`) added to
  `Models()`.
- `persistence.RefreshTokenRepository` with `conn(ctx, db)`, `Unscoped()` lookup by hash,
  `FOR UPDATE` (`clause.Locking`).
- Erasure (`account_data_repository.go:27`): `{"refresh_tokens", "user_id = @user",
  "revoked_at = COALESCE(revoked_at, now())"}` and `"refresh_tokens"` first in `purgeOrder`.
- Config (`config.go`): `JWT_TTL` default `15m`; `REFRESH_IDLE_TTL` (default `24h`),
  `REFRESH_MAX_TTL` (default `168h`), both positive, idle ≤ max. `.env.example` documents them.
- Wiring in `build_deps.go`; routes in `routes.go` next to register/login (public).
- Testsupport: an in-memory `RefreshTokenRepository` fake in `NewRepositories()`, a
  deterministic fake `RefreshTokens`.

### 4.5 Rate limiting of the auth routes (ADR 0034)

Layering: the counting is an **application port** with an in-memory **infrastructure**
adapter; per-IP limits are a **presentation middleware** (the IP is an HTTP concept); the
per-email limit lives in the **`LoginUser` use case** (only it knows the normalized email and
whether the attempt failed).

- **Port** `application.AttemptLimiter` (`application/attempt_limiter.go`):
  `Check(key string) (retryAfter time.Duration, allowed bool)` (doesn't count) and
  `Record(key string)` (counts one attempt).
- **Domain error**: `domainerr.ErrTooManyRequests` and `domainerr.TooManyRequests(retryAfter)`
  returning an error that wraps the sentinel and carries `RetryAfter`. `shared.RespondError`
  maps it to **429** `too_many_requests` and sets `Retry-After` (seconds, rounded up, ≥ 1).
- **Adapter** `infrastructure/ratelimit/fixed_window.go`: `FixedWindow{Limit, Window, Now
  func() time.Time, MaxKeys}`; a mutex-guarded map of `key → {count, windowStart}`; expired
  windows are reset on access and swept when the map passes `MaxKeys` (default 100 000; when
  still full after the sweep, the oldest windows are dropped) so random emails can't exhaust
  memory. In memory, per process — consistent with the one-instance assumption (ADR 0026).
- **Middleware** `presentation/api/shared/rate_limit.go`: `RateLimitByIP(limiter, scope
  string)` → key `scope + ":" + c.ClientIP()`; `Check` → 429 if blocked; else `Record` and
  `c.Next()` (every attempt counts, successful or not). Mounted on `POST /auth/login`
  (`login`), `POST /auth/register` (`register`) and `POST /auth/refresh` (`refresh`). Logout
  isn't limited (it only revokes).
- **Per email** in `LoginUser`: optional field `EmailAttempts application.AttemptLimiter`
  (**nil = no limit**, so the existing `LoginUser` tests need no change beyond D1b). Key
  `"login-email:" + NormalizeEmail(email)`; `Check` first → `TooManyRequests` without hashing;
  `Record` only on a failed attempt (unknown email or wrong password), so typing the password
  right isn't throttled. The 429 is returned for unknown emails too (no account oracle).
- **Defaults** (env, format `N/duration`, `0` disables): `RATE_LIMIT_LOGIN_IP=20/15m`,
  `RATE_LIMIT_LOGIN_EMAIL=5/15m` (failures), `RATE_LIMIT_REGISTER_IP=5/1h`,
  `RATE_LIMIT_REFRESH_IP=120/15m` (refresh tokens can't be guessed; this only caps load, and
  must stay well above the BFF's refresh rate for users behind one NAT).
- **Client IP**: `TRUSTED_PROXIES` (comma-separated IPs/CIDRs) is passed to Gin's
  `SetTrustedProxies`; **default empty = trust no proxy** (Gin trusts all by default, which
  would let anyone spoof `X-Forwarded-For` — the code must call `SetTrustedProxies` always).
  `.env.example` sets `TRUSTED_PROXIES=127.0.0.1,::1` because the BFF runs on the same host.
  With a trusted peer, `c.ClientIP()` takes the right-most untrusted `X-Forwarded-For` entry.
- **BFF side** (front, section 6.3): every call to core (auth handlers, refresh, proxy) sets
  `X-Forwarded-For: <client ip>`, where the client IP is the right-most entry of the incoming
  `X-Forwarded-For` that Next's server / the fronting proxy appended (never an entry the
  browser could have written first), falling back to `x-real-ip`; with none, the header is
  omitted. The developer verifies what Next 16 `next start` sets locally and tests the
  extraction. The BFF passes 429 envelopes and `Retry-After` through unchanged.
- **Wiring**: `Services` gets the four limiters; `testsupport.NewServer` leaves them nil
  (= unlimited), so existing HTTP tests that register many users from one test IP are
  unaffected; new tests set them.
- **E2E**: Playwright starts core with raised limits (`RATE_LIMIT_*=10000/1m`), because every
  test registers users from 127.0.0.1. The 429 behavior is covered by core's unit and HTTP
  tests, by the front's BFF/ViewModel/component tests, and end to end by the tester's smoke
  test (section 9) against a core with low limits. No E2E spec trips a limit.

## 5. Security review of core (read-only, 2026-12-09)

Severity: **High** (exploitable now), **Medium** (exploitable under realistic conditions or
DoS), **Low** (hardening), **Info** (checked, no issue).

### 5.1 CORS
- **Info — not needed.** Nothing in `core/internal` or `core/cmd` sets `Access-Control-*`
  (grep). With the BFF (ADR 0026) every browser request is same-origin to Next.js; core is
  called server-to-server, where CORS doesn't apply. The absence of CORS headers is itself the
  deny: browsers neither let other origins read core's responses nor send it preflighted
  requests (anything with `Authorization` or `Content-Type: application/json`).
  **Decision (ADR 0032): no CORS middleware; core deployed privately; any future
  cross-origin client gets an explicit allow-list through a new ADR.**
- **Low — core listens on every interface** (`cmd/api/main.go:99`, `Addr: ":" + cfg.Port`).
  Fine locally; deployments must keep it private. Documented in ADR 0032, no code change.

### 5.2 SQL injection — **no issue found**
Every query passes values as bound parameters (`?` or `sql.Named`). The places that build SQL
by concatenation use only constants:
- `persistence/account_data_repository.go:75-80` (Erase) and `:127` (Purge): table names,
  owner clauses and scrub assignments come from the constant `erasure`/`purgeOrder` lists
  (`:27-48`); the user ID is `sql.Named("user", …)`.
- `persistence/tag_assignment_repository.go:119`, `:186`, `:219-223` (the `?tags=` filter,
  `GROUP BY`/`HAVING`): `column` comes from the `itemColumn` switch (`:32-43`), a whitelist
  of three constants; tag IDs are parsed UUIDs bound with `IN ?`; `HAVING COUNT(...) = ?` is
  bound.
- `persistence/occurrence_override_repository.go:78`, `:104`, `:120`, `:141`: `column` from the
  `parentColumn` switch (`:54-63`).
- `persistence/page.go:12` (`ORDER BY`): every caller passes a literal
  (`bank_account_repository.go:74`, `card_repository.go:73`, `expense_repository.go:157`,
  `invoice_import_repository.go:186`, `tag_repository.go:80`, `tag_rule_repository.go:146`,
  `bank_repository.go:28`); there is no client-controlled sorting.
- GORM inline conditions (`First(&m, "id = ? AND user_id = ?", …)`, e.g.
  `user_repository.go:60/69`) always use a literal with placeholders, never a bare
  user-supplied string (the known GORM pitfall).
- Description matching of tag rules runs in Go, not in SQL (no `LIKE` anywhere in
  persistence).
- **Rule to keep** (review checklist): any dynamic identifier must come from a switch/whitelist
  in the same file; no `fmt.Sprintf` into SQL.

### 5.3 CSRF / XSRF
- **Info — core is not CSRF-exposed.** Authentication is only the `Authorization: Bearer`
  header (`shared/require_auth.go:22-24`); core sets and reads no cookies, so a cross-site page
  can't make the browser send credentials to it.
- **Low — public JSON routes accept any Content-Type** (`shared/bind.go:8`,
  `ShouldBindJSON` decodes regardless of the header). A cross-site "simple" `text/plain` POST
  can reach `/auth/register`/`/auth/login` (and, after C1, `/auth/refresh`/`/auth/logout`)
  without a preflight. No cookie is involved, so impact is limited to account-creation spam and
  Argon2 CPU use; core is private behind the BFF anyway. **Fix S3**: require
  `application/json` for bodies (415).
- **The BFF is cookie-authenticated, so it needs CSRF protection** — designed in ADR 0032 and
  section 6.3: `SameSite=Lax`, Origin/`Sec-Fetch-Site` check on unsafe methods, required
  `X-CSRF-Protection: 1` header (cross-origin pages can't send it without a preflight the BFF
  never grants). No CSRF token state. The proxy only forwards GETs to core's read-only GETs
  (checked: no GET route mutates; `GET /imports/:id/events` only reads).

### 5.4 XSS and response hardening
- **Info — core only returns JSON** through `shared.Respond`/`WriteError`
  (`shared/bind.go:32`, `shared/respond_error.go`), `Content-Type: application/json`, and Go's
  encoder escapes `<`, `>`, `&`. SSE data is `json.Marshal` output with constant event names
  (`shared/sse.go:28-37`, `v1/invoice_import_controller.go:100/110`), so no event or newline
  injection. No HTML is rendered except Swagger UI.
- **Info — error messages echo input** (e.g. `domain/entity/user.go:71`, `invalid email %q`;
  `shared/respond_error.go:48` passes decoder errors to 400s). Safe as JSON; the front never
  renders server messages (ADR 0028). They aren't logged (only 500s are,
  `respond_error.go:34`).
- **Low — S1: no security headers** on API responses (no `nosniff`, no `Cache-Control` for
  financial data, no framing protection). **Fix S1** (ADR 0032).
- **Medium — S2: JSON bodies are unbounded.** Only the upload has a limit
  (`v1/invoice_import_controller.go:44`); any other route reads up to `ReadTimeout` 60 s
  (`cmd/api/main.go:103`) of body. **Fix S2**: 1 MiB cap (413) except on the upload route.
- **Medium — S5: no rate limiting on `/auth/login` and `/auth/register`**
  (`v1/routes.go:115-116`; refresh/logout after C1). Password brute force and Argon2 CPU
  exhaustion are possible. **Fixed in C1 (D2): section 4.5, ADR 0034.**
- **Low — S6: Swagger UI on by default** (`infrastructure/config/config.go:68`,
  `DOCS_ENABLED` default `true`). Exposes the API map, no secrets. **Fixed in C1 (D3).**
- **Info — JWT**: HS256 pinned, issuer and expiry required (`infrastructure/auth/jwt.go:38-45`);
  secret ≥ 32 bytes enforced (`config.go:52`); login timing equalized with a dummy hash
  (`application/user/login_user.go:19-31`). Uploads checked for `%PDF-` and size.
- **Front-side rules** (ADR 0032): React escaping only, `react/no-danger` as an error, data
  never used in `href` except internal paths, nonce CSP from `proxy.ts`, headers from
  `next.config.ts`.

### 5.5 Back-end security tasks (C1)
- **S1** `shared/security_headers.go`: middleware mounted in `api/router.go` for every route:
  `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`; for `/api/v1/*` also
  `Cache-Control: no-store`, `X-Frame-Options: DENY`, `Content-Security-Policy: default-src
  'none'; frame-ancestors 'none'`. Not on `/swagger/*` beyond the first two.
- **S2** `shared/limit_body.go`: `http.MaxBytesReader` of 1 MiB on requests with a body,
  except `POST /bank-accounts/:id/invoices`; an exceeded limit → 413 `payload_too_large`.
- **S3** `shared/require_json.go` (or inside `BindJSON`): a request with a non-empty body to a
  JSON route whose `Content-Type` isn't `application/json` (parameters allowed) → 415
  `unsupported_media_type`. `ErrorData.Code` doc comment lists the new codes (`payload_too_large`,
  `unsupported_media_type`, `too_many_requests`); OpenAPI regenerated; `@Failure 413/415`
  added where bodies are accepted, `@Failure 429` on login, register and refresh.
- **S5** rate limiting: section 4.5.
- **S6** `DOCS_ENABLED` default `false`, `.env.example` sets `true`, CLAUDE.md updated.

## 6. Phase F1 in detail — front-end developer

### 6.0 Dependencies (approved)
Runtime: `next`, `react`, `react-dom`, `@heroui/react`, `@heroui/styles`,
`@tanstack/react-query`, `zustand`, `server-only`, `next-themes`, `next-intl`,
`react-hook-form`, `zod`, `@hookform/resolvers`. Dev: `typescript`, `@types/node`,
`@types/react`, `@types/react-dom`, `tailwindcss`, `@tailwindcss/postcss`, `eslint`,
`eslint-config-next`, `prettier`, `vitest`, `@vitejs/plugin-react`, `jsdom`,
`@testing-library/react`, `@testing-library/user-event`, `@testing-library/jest-dom`,
`@playwright/test`, `@axe-core/playwright`, `openapi-typescript`, `swagger2openapi`. Anything
else needs a plan change.

### 6.1 Folder structure (`front/`)

```
front/
├── package.json  pnpm-lock.yaml  tsconfig.json (strict, noUncheckedIndexedAccess, paths @/*)
├── next.config.ts            # next-intl plugin; security headers (ADR 0032)
├── postcss.config.mjs  eslint.config.mjs (react/no-danger: error; no-restricted-imports for layers)
├── .prettierrc (printWidth 100, single quotes)  vitest.config.mts  vitest.setup.ts  playwright.config.ts
├── .env.example              # CORE_API_URL=http://localhost:8080, APP_ORIGIN=, SESSION_COOKIE_SECURE=
├── .gitignore                # node_modules, .next, coverage, playwright-report, test-results, .env*.local
├── messages/pt-BR.json       # all UI text, namespaced: common, shell, auth, home, errors, validation, theme
├── scripts/generate-api-types.mjs   # exports generate() reused by the drift test
├── src/
│   ├── proxy.ts              # route guard (et_refresh presence) + CSP nonce header
│   ├── i18n/request.ts       # getRequestConfig: locale pt-BR, timeZone America/Sao_Paulo, messages
│   ├── i18n/config.ts        # locales = ['pt-BR'], defaultLocale; AppConfig typing (global.d.ts)
│   ├── app/
│   │   ├── layout.tsx        # <html lang={locale}>, NextIntlClientProvider, <Providers nonce>
│   │   ├── providers.tsx     # 'use client': QueryClientProvider, ThemeProvider (next-themes), LiveRegion
│   │   ├── globals.css       # tailwindcss, @heroui/styles, reduced-motion rules
│   │   ├── not-found.tsx  error.tsx
│   │   ├── (auth)/layout.tsx  (auth)/login/page.tsx  (auth)/register/page.tsx
│   │   ├── (app)/layout.tsx  (app)/page.tsx           # "/" HomeView (placeholder until F5)
│   │   └── bff/
│   │       ├── auth/login/route.ts  auth/register/route.ts  auth/logout/route.ts
│   │       └── core/[...path]/route.ts                # GET POST PUT PATCH DELETE → proxy
│   ├── server/bff/           # 'server-only'; plain functions (Request, deps) → Response
│   │   ├── bff-config.ts  session-cookies.ts  csrf-guard.ts  bff-envelope.ts  client-ip.ts
│   │   ├── core-auth-client.ts     # login, register, refresh, logout calls to core
│   │   ├── refresh-coordinator.ts  # single-flight + 30 s result cache per refresh-token hash
│   │   ├── session.ts              # ensureFreshSession(request): tokens + cookies to set
│   │   ├── auth-handlers.ts  core-proxy.ts
│   │   └── content-security-policy.ts  # buildCsp(nonce, isDev)
│   ├── shared/
│   │   ├── domain/  money.ts  year-month.ts  calendar-date.ts  page.ts  app-error.ts
│   │   ├── infrastructure/
│   │   │   ├── api/core-schema.d.ts (generated)  api/core-types.ts (aliases)
│   │   │   ├── api/envelope.schema.ts  api/page.schema.ts  # zod, ADR 0027
│   │   │   ├── http/http-client.ts   # interface HttpClient + FetchHttpClient (sends X-CSRF-Protection)
│   │   │   ├── http/to-app-error.ts
│   │   │   └── http/page-mapper.ts
│   │   ├── presentation/
│   │   │   ├── errors/error-message-key.ts   # AppError → message key (errors.*)
│   │   │   ├── forms/map-server-error.ts     # AppError → setError on a react-hook-form
│   │   │   ├── forms/form-text-field.tsx     # Controller + HeroUI TextField + translated FieldError
│   │   │   ├── forms/form-error-summary.tsx
│   │   │   ├── query/query-client.ts
│   │   │   ├── navigation/nav-items.ts  hooks/use-route-focus.ts
│   │   │   └── components/ app-shell-view.tsx top-bar.tsx bottom-nav.tsx more-sheet.tsx side-nav.tsx
│   │   │                    skip-link.tsx page-header.tsx live-region.tsx theme-toggle.tsx
│   │   │                    loading-state.tsx error-state.tsx empty-state.tsx
│   │   └── di/container.ts
│   └── features/
│       ├── auth/
│       │   ├── domain/entities/user.entity.ts
│       │   ├── domain/validation/login.schema.ts  register.schema.ts   # zod, message keys
│       │   ├── domain/repositories/auth.repository.ts
│       │   ├── application/use-cases/ login-user  register-user  logout-user  get-current-user (.use-case.ts)
│       │   ├── infrastructure/api/auth.api.ts  api/user.response.ts (zod)
│       │   ├── infrastructure/mappers/user.mapper.ts
│       │   ├── infrastructure/repositories/auth.repository.impl.ts
│       │   └── presentation/
│       │       ├── view-models/ use-login  use-register  use-current-user  use-logout (.view-model.ts)
│       │       └── components/ login-view.tsx register-view.tsx user-menu.tsx password-field.tsx
│       └── home/presentation/components/home-view.tsx
├── tests/   # mirrors src/ (section 8.2)
└── e2e/     # Playwright specs and fixtures (section 8.3)
```

Dependency rule (review + ESLint `no-restricted-imports` where cheap): `presentation` never
imports `infrastructure` (use cases come from `shared/di`); `domain` imports nothing from
React, Next, next-intl or `fetch` (zod allowed); generated types and response schemas only in
`infrastructure`; `src/server/**` only from `src/app/bff/**` and `src/proxy.ts`; no literal UI
text in JSX.

### 6.2 Routes

| Path | Access | Content |
|---|---|---|
| `/login` | public | Email, password (show/hide), submit; link to `/register`; `?reason=expired` banner announced politely |
| `/register` | public | Name, email, password (show/hide, min-length hint); link to `/login` |
| `/` | authenticated | Home placeholder: `h1` greeting with the first name, a line saying the dashboard comes later; no fake data |
| unknown | any | `not-found.tsx`, link home |

`proxy.ts` matcher: everything except `/_next/*`, `/bff/*` and static files. It always sets
the CSP with a fresh nonce (`x-nonce` request header for the layout). Page without
`et_refresh` → 307 `/login?next=<path+query>`; `/login`/`/register` with `et_refresh` → 307 `/`.
A dead refresh cookie can't loop: the first proxied call fails refresh, the BFF deletes both
cookies, then the client navigates to `/login`.

### 6.3 BFF (ADR 0026, 0031, 0032)

Handlers are plain functions `(request: Request, deps) => Promise<Response>` with
`deps = {fetch, config, now, coordinator}`; route files bind real deps. Cookies are read from
the request and written as `Set-Cookie` on the response (no `next/headers`), so Vitest calls
them directly. Nothing logs bodies, cookies, tokens or emails.

- **CSRF guard** (`csrf-guard.ts`), on every non-GET/HEAD `/bff/*` request, before anything
  else: `Origin` must equal `APP_ORIGIN` (default: the request URL's origin); when `Origin` is
  absent, `Sec-Fetch-Site` must be `same-origin`; and `X-CSRF-Protection: 1` must be present.
  Otherwise 403 `{code: "forbidden"}` and core isn't called.
- **Cookies** (`session-cookies.ts`): `et_access` and `et_refresh`, `HttpOnly`,
  `SameSite=Lax`, `Path=/`, `Secure` unless `SESSION_COOKIE_SECURE=false`, `Max-Age` from
  `expiresAt`/`refreshExpiresAt`; deletion sets both with `Max-Age=0`.
- **`POST /bff/auth/login|register`**: forward the JSON to core → on 200/201 set both cookies
  and answer the envelope with `data: {user}` only (no token fields), same status; errors pass
  through (status and envelope) with no cookie.
- **`POST /bff/auth/logout`**: if `et_refresh` exists call core `POST /auth/logout`
  (failures ignored) → delete both cookies → 204.
- **Session freshness** (`session.ts` + `refresh-coordinator.ts`): `ensureFreshSession`
  returns the access token to use and cookies to set. Access cookie present and `exp`
  (decoded from the JWT payload, no verification) more than 30 s away → use it. Else, with
  `et_refresh` → `coordinator.refresh(refreshToken)`: keyed by SHA-256 of the token; an
  in-flight call is shared; a finished result is kept 30 s; failures aren't cached. No refresh
  cookie → no session. A refresh answered **429** (or 5xx/network) is transient: cookies are
  kept, the request gets that 429 (with `Retry-After`) or 502, and nothing is cached.
- **Client IP** (`client-ip.ts`, ADR 0034): every call to core (auth handlers, refresh, proxy)
  sets `X-Forwarded-For` to the right-most entry of the incoming `X-Forwarded-For` (the one
  appended by Next's server or the fronting proxy), else `x-real-ip`, else omitted. Verify what
  Next 16 `next start` and `next dev` set, and unit-test the extraction with spoofed left-most
  entries.
- **`/bff/core/[...path]`** (`dynamic = 'force-dynamic'`, Node runtime), in order:
  1. CSRF guard (unsafe methods);
  2. first segment `auth`, or any `.`/`..`/empty segment → 404 `{code: "not_found"}`;
  3. `ensureFreshSession`; no session or refresh failure → 401 `{code: "unauthorized"}` and
     both cookies deleted;
  4. `fetch(CORE_API_URL + "/api/v1/" + segments.map(encodeURIComponent).join("/") + search,
     {method, headers: {authorization, content-type?, accept?}, body: request.body,
     duplex: "half", signal: request.signal, redirect: "manual", cache: "no-store"})` —
     browser `Cookie`, `Authorization` and other headers are not forwarded;
  5. core 401 on GET/HEAD with no refresh done in this request → refresh once and retry; still
     401 (or a non-replayable method) → 401 to the client and both cookies deleted;
  6. network failure → 502 `{code: "bad_gateway"}`;
  7. `new Response(upstream.body, {status, headers: content-type, cache-control, retry-after,
     x-accel-buffering + Set-Cookie of any refresh})` — streamed, never buffered (SSE).
- BFF envelopes: `{status: "error", message: "<English status text>", data: {code},
  timestamp}` (seconds, UTC), like core.
- **CSP and headers**: `proxy.ts` sets `Content-Security-Policy` from
  `buildCsp(nonce, isDev)` (ADR 0032); the root layout reads `x-nonce` and passes it to
  `ThemeProvider`; `next.config.ts` adds `nosniff`, `Referrer-Policy`,
  `Permissions-Policy`, HSTS in production.

### 6.4 HTTP client, envelope, errors, pages

- `HttpClient`: `get<T>(path, schema, query?)`, `post<T>(path, schema, body?)`, `put`,
  `patch`, `delete` → the parsed `data` (`void` for 204). `FetchHttpClient(baseUrl, fetch)`:
  same-origin, `credentials: "same-origin"`, JSON bodies, `X-CSRF-Protection: 1` on unsafe
  methods, query via `URLSearchParams` skipping `undefined`.
- The success envelope and `data` are parsed with zod (`envelopeSchema(schema)`); a non-JSON
  body or a failed parse → `UnexpectedResponseError`.
- `AppError` (`shared/domain/app-error.ts`, `kind` discriminant): `ValidationError` (422,
  400, 413, 415), `NotFoundError` (404), `ConflictError` (409), `SessionExpiredError` (401
  from `/bff/core/*`), `InvalidCredentialsError` (401 from `/bff/auth/login`),
  `UnavailableError` (503 with `retryAfter`, 502), `RateLimitedError` (429 with `retryAfter`
  from `Retry-After`), `ForbiddenError` (403), `NetworkError`,
  `UnexpectedResponseError` (500, bad body). The server message is kept for debugging only.
  The auth API passes `context: "credentials"` so its 401 becomes `InvalidCredentialsError`.
- `Page<T>`/`PageRequest` in `shared/domain/page.ts`; `pageSchema(item)` +
  `mapPage(dto, mapItem)`; `toPageQuery` drops defaults. Used from F2; tested in F1.
- `errorMessageKey(error, overrides?)` → an `errors.*` key; register overrides 409 with
  `errors.emailTaken`. Views translate with `useTranslations`.

### 6.5 Forms (ADR 0033) and auth flow

- **Schemas** (`register.schema.ts`): `name` trimmed, required; `email` trimmed, lowercased
  (like core's `NormalizeEmail`), `z.email()`; `password` 8–256 characters **counted in code
  points** (`[...s].length`, like core's `utf8.RuneCountInString`). `login.schema.ts`: both
  required. Messages are keys (`validation.required`, `validation.email`,
  `validation.password.tooShort`, `validation.password.tooLong`).
- **ViewModels** (`useLoginViewModel` as the model): `useForm({resolver: zodResolver(schema),
  mode: "onTouched", shouldFocusError: false})`, a `useMutation` around the use case,
  `onSubmit = form.handleSubmit(mutate, focusSummary)`; server errors through
  `mapServerError` (401 → root error `errors.invalidCredentials`; 409 on register → field
  `email` with `errors.emailTaken`; 422 → root `errors.validation`; 429 → root
  `errors.tooManyAttempts` with the wait in minutes (ICU plural), submit disabled until it
  passes; others → root by kind).
  Returns `{form, onSubmit, isSubmitting, rootError, summaryRef}`.
- **Register** → `RegisterUserUseCase` (re-validates with the schema) → `POST
  /bff/auth/register` → `User` → `setQueryData(['me'], user)` → `router.replace(safeNext ??
  "/")`.
- **Login** → same with `/bff/auth/login`.
- **Current user**: `useCurrentUserViewModel` = `useQuery(['me'], getCurrentUser)` (`GET
  /bff/core/me`) for the shell and home.
- **Logout**: user menu → `LogoutUserUseCase` (`POST /bff/auth/logout`) →
  `queryClient.clear()` → `router.replace("/login")`, even if the call fails.
- **Expiry / deleted account**: any `SessionExpiredError` (global cache `onError`) → clear →
  `router.replace("/login?reason=expired")` (the BFF already deleted the cookies). Refreshes
  are invisible to the client.

### 6.6 i18n and value objects (ADR 0028)

- `messages/pt-BR.json`, ICU, typed through `AppConfig` (`src/global.d.ts`); `useTranslations`
  in Views, `getTranslations` in server components (`generateMetadata` page titles).
- `money.ts`: `type Money = string & {__brand: "Money"}`; `parseMoney(apiString)` (strict
  `^-?\d+(\.\d{1,2})?$`), `parseMoneyInput(ptBR)` (accepts `1.234,56`, `1234,5`, `R$ 10`,
  `-3,00`; rejects `1,2,3`, `abc`, three decimals), `toCents`/`fromCents` (`bigint`),
  `addMoney`, `formatMoney(m, locale)` (`R$ 1.234,56`, `-R$ 10,00`; exact via the string
  overload of `Intl.NumberFormat`).
- `year-month.ts`: `parseYearMonth`, `addMonths`, `formatYearMonth(ym, locale)` ("dezembro de
  2026"), `formatYearMonthShort`, `currentYearMonth(now, timeZone)`.
- `calendar-date.ts`: `parseCalendarDate`, `formatDate` ("09/12/2026"), `formatDateLong`
  ("9 de dezembro de 2026", for accessible labels), `today(now, timeZone)`.
- Views get `locale`/`timeZone` from `useLocale()`/`useTimeZone()`; F1 uses them only in
  tests and F2+ consumes them.

### 6.7 Mobile-first layout, accessibility and theme (ADR 0030)

- **Shell, phone (base styles, ~360px):** sticky top bar (`header`): app name, account menu
  button (44px, accessible name) opening a HeroUI menu with the user's name, theme toggle and
  "Sair". Bottom navigation (`nav` labelled "Principal"), fixed, safe-area padding, items ≥ 44px
  with icon **and** text, `aria-current="page"` on the active one; up to 4 destinations plus
  "Mais" (a sheet listing the rest — in F1 only "Início", so "Mais" appears when there are
  more than 5 entries; the component and its test exist from F1). `main` gets bottom padding
  so content never hides under the bar.
- **`lg` and up:** left sidebar (`nav`, same label and items from `nav-items.ts`).
- **Auth pages:** single column, full width on phones, max-width card from `sm`; `type="email"`,
  `autocomplete` (`email`, `current-password`, `new-password`, `name`).
- **Accessibility base, reused by every phase:** skip link to `#main`; landmarks; one `h1` per
  page; `useRouteFocus` focuses the `h1` after client navigation; visible focus ring (never
  removed); `FormErrorSummary` (role `alert`, receives focus, links to fields); fields with
  `isInvalid` + translated `FieldError` (linked by `aria-describedby`); password toggle is a
  button with a name and `aria-pressed`; one polite `LiveRegion` for toasts and async status;
  submit buttons with spinner, `aria-busy` and text; reduced motion disables transitions; `rem`
  sizes; layout survives 200% zoom and 320px width.
- **Theme toggle:** three options (Sistema, Claro, Escuro) as a radio group in the account
  menu; persisted by `next-themes`; contrast checked by axe in both themes.

## 7. Work split

Two developers in parallel from day one. The **contract between them is ADR 0031 + section
4.1** (routes, DTO fields, 401/429 shapes); neither waits for the other until the E2E step.

### 7.1 Back-end developer — B1, then C1 (`core/`, `docker/`)
Order (each test-first; the existing-test edits allowed are exactly D1a and D1b):
1. **B1 (first, it's small and unblocks E2E)**: `docker/postgres/init/02-create-e2e-db.sql`
   (`CREATE DATABASE expenses_e2e OWNER expenses;`), comment in `docker-compose.yaml`, core
   section of `CLAUDE.md` (e2e database and the one-time `docker compose exec postgres
   createdb -U expenses expenses_e2e` for existing volumes).
2. **C1a, contract first**: DTOs, `UserController` annotations for `/auth/refresh` and
   `/auth/logout`, the new error codes, `go generate ./internal/presentation/docs/...` — then
   tell the main session, so the front can regenerate its types early (the handlers may still
   be in progress; `TestOpenAPIMatchesRoutes` must pass when C1 is reported done).
3. **C1b, refresh tokens** (sections 4.2–4.4): entity, port, `OpaqueTokens`, migration 00008,
   repository, `authsession.Issuer`, `RefreshSession`, `LogoutUser`, `LoginUser`/
   `RegisterUser` with `Sessions` (D1b), erasure and purge (D1a), config (15m / 24h / 168h),
   wiring.
4. **C1c, rate limiting** (section 4.5): `AttemptLimiter` port, `TooManyRequests` error and
   429 mapping, `FixedWindow`, `RateLimitByIP` middleware, per-email check in `LoginUser`,
   `TRUSTED_PROXIES` + `SetTrustedProxies`, `RATE_LIMIT_*` config.
5. **C1d, hardening** (section 5.5): S1 headers, S2 body cap, S3 JSON content type, S6 docs off
   by default.
6. `.env.example` (new variables, `DOCS_ENABLED=true`, `TRUSTED_PROXIES=127.0.0.1,::1`),
   CLAUDE.md (auth paragraph: access + refresh tokens, `/auth/refresh`, `/auth/logout`, rate
   limits, trusted proxies, security headers and limits, new config), full suite green.

### 7.2 Front-end developer — F1 (`front/`)
Each step test-first; steps marked ∥ are independent once step 1 is done.

**What the front stubs until C1 lands:**
- The auth response schemas (`user.response.ts`, BFF `core-auth-client.ts`) are written from
  ADR 0031/section 4.1, not from the generated types. Until C1a's doc is regenerated, the
  refresh/logout DTO types live in `src/shared/infrastructure/api/core-pending-types.ts`
  (handwritten, marked to delete); after `pnpm api:types` on C1a's doc, that file is deleted
  and the schemas get the compile-time check against the generated types (ADR 0027).
- Every BFF and repository test fakes core with fixtures in
  `tests/server/bff/fixtures/core-auth.ts` (login/register with `refreshToken`, `expiresAt`,
  `refreshExpiresAt`; refresh 200/401/429; logout 204; envelopes with `Retry-After`).
- Running the app by hand against core needs C1 (today's login has no refresh token, so the
  strict schema rejects it); until then, work through unit and component tests. Playwright
  waits for B1 + C1.
1. Delete `front/` entirely (Q6, test deletion approved), scaffold Next.js 16 + TypeScript
   strict + pnpm, add the approved dependencies, Tailwind v4 + HeroUI styles, next-intl
   (no routing), ESLint, Prettier, Vitest (jsdom default, `node` for `tests/server/**`),
   Playwright with `mobile` and `desktop` projects. Scripts: `dev`, `build`, `start`, `lint`,
   `typecheck`, `test`, `e2e`, `api:types`, `format`.
2. ∥ `api:types` + `core-schema.d.ts` + drift test — **regenerate after C1's OpenAPI change**
   (the auth DTOs change).
3. ∥ Shared domain: `money`, `year-month`, `calendar-date`, `page`, `app-error`.
4. ∥ BFF: cookies, CSRF guard, client IP, envelope, core auth client, refresh coordinator,
   session, auth handlers, proxy, CSP, `proxy.ts` — against the stubs above.
5. HTTP client, envelope/page schemas, error mapping (after 3).
6. Auth feature: schemas → use cases (fake repository) → API, response schema, mapper,
   repository → ViewModels → Views (after 2, 3, 5).
7. Shell, shared components, forms base, theme, home (after 6 for the user menu).
8. Playwright specs and fixtures (after B1, C1 and 4–7).
9. Update `CLAUDE.md`: the `front/` row, the front commands (replacing Angular's), a short
   "front — MVVM" architecture paragraph (layers, BFF, i18n, forms, tests layout).

### 7.3 Parallelism and sync points

| When | Back-end | Front-end |
|---|---|---|
| Day 1 | B1, then C1a (contract + doc) | Steps 1–7 against the stubs |
| C1a reported | C1b–C1d | `pnpm api:types`, delete `core-pending-types.ts`, fix type errors |
| C1 reported done | — (SE review of C1 can start) | Manual run against core; step 8 (E2E) |
| Both done | SE reviews the whole diff, then the tester runs everything | |

## 8. Test plan (written first, by file)

### 8.1 Core (Go, `core/tests/…` mirroring `internal/`)
- `domain/entity/refresh_token_test.go` — `ExpiresAt = min(idle, family)`, `Usable` at the
  boundaries, `MarkUsed`, `WasPresented` for used and revoked.
- `application/authsession/issuer_test.go` — `Start` stores only the hash and a new family,
  returns both expiries; `Rotate` keeps the family and its absolute expiry.
- `application/user/refresh_session_test.go` — success rotates (old marked used, new usable,
  same family); unknown → 401; expired → 401; family max age reached → 401; **reuse** of a used
  token → 401 and every token of the family revoked (and the revocation persisted although the
  call failed); revoked → 401; deleted user → 401; audit `created_by` = the user.
- `application/user/logout_user_test.go` — revokes the family (the successor too); unknown and
  already revoked → no error; afterwards refresh → 401.
- `application/user/login_user_test.go`, `register_user_test.go` — **new cases**: the response
  has a refresh token and both expiries; the stored row has the hash, never the plain token.
- `infrastructure/auth/opaque_tokens_test.go` — 43-char base64url, unique over many calls,
  hash deterministic, hex SHA-256 of the plain value.
- `infrastructure/persistence/refresh_token_repository_test.go` — create/find by hash
  (including revoked and soft-deleted rows), unique hash, `RevokeFamily` touches only the
  family, `FOR UPDATE` serializes two concurrent rotations (the second sees `used_at`).
- `infrastructure/persistence/account_data_repository_test.go` — **D1a fixture entries**; the
  existing erase/purge tests then prove the tokens are revoked + soft-deleted and purged.
- `infrastructure/persistence/models_test.go` — existing `TestModelsMatchSchema` covers the
  new model (no change).
- `infrastructure/config/config_test.go` — new defaults (15m / 24h / 168h, docs off, rate
  limits, no trusted proxies) and validation (TTLs, `N/duration` format, `0` disables, bad
  CIDR rejected).
- `domain/domainerr/…_test.go` — `TooManyRequests(d)` wraps `ErrTooManyRequests` and exposes
  `RetryAfter`.
- `infrastructure/ratelimit/fixed_window_test.go` (fake clock) — allows `Limit` records, blocks
  the next with `retryAfter` = time to window end; a new window resets; keys independent;
  `Check` doesn't count; `MaxKeys` sweep drops expired keys first and bounds the map; safe
  under concurrent use (`-race`).
- `application/user/login_user_test.go` — **new cases** with a fake limiter: blocked email →
  429 error without calling the hasher; failures recorded for wrong password and unknown email;
  success not recorded; nil limiter = unlimited (the existing cases stay as they are).
- `presentation/api/shared/rate_limit_test.go` — per-IP key, 429 envelope with `Retry-After`
  rounded up, every attempt counted.
- `presentation/api/shared/respond_error_test.go` — **new case** for the 429 mapping.
- `presentation/api/router_test.go` (or the HTTP tests of `/auth/*`) — **new cases**: login
  limited per IP and per email, register per IP, refresh per IP; `X-Forwarded-For` ignored from
  an untrusted peer and honoured from a trusted one; logout not limited; limits nil in
  `testsupport` keep the existing HTTP tests untouched.
- `presentation/api/v1/user_controller_test.go` (or the existing HTTP test file of the user
  routes) — new cases: refresh and logout over HTTP, envelopes, 401 shapes; login response
  fields.
- `presentation/api/shared/security_headers_test.go`, `limit_body_test.go`,
  `require_json_test.go` — headers on API and Swagger routes, 413 above 1 MiB and not on the
  upload route, 415 for `text/plain` bodies, JSON with `; charset=utf-8` accepted, GET without
  body unaffected.
- `presentation/docs/v1` — `TestOpenAPIMatchesRoutes` passes after regeneration.

### 8.2 Front (Vitest; component tests query by role/label only, rendered inside
`NextIntlClientProvider` with the real `pt-BR.json` via a `renderWithProviders` helper)
- **Shared domain** — `tests/shared/domain/money.test.ts` (parse cases of 6.6, `toCents("0.1")
  === 10n`, `toCents("-0.05") === -5n`, round trip, `addMoney("0.1","0.2") === "0.30"`, huge
  values exact, `formatMoney` with normalized non-breaking spaces);
  `year-month.test.ts` (invalid `2026-13`, `addMonths` across years and negative,
  `currentYearMonth` at 2026-12-01T02:00Z in São Paulo is `2026-11`);
  `calendar-date.test.ts` (`formatDate("2026-12-09") === "09/12/2026"` with `TZ` set to
  `America/Sao_Paulo` and `Asia/Tokyo`, invalid `2026-02-30`, `today` at the boundary);
  `page.test.ts`; `app-error.test.ts`.
- **Shared infrastructure** — `http/http-client.test.ts` (URL/query building, JSON body,
  `X-CSRF-Protection` on unsafe methods only, 204, `NetworkError`); `http/to-app-error.test.ts`
  (each status/code → kind, both 401 contexts, 413/415 → validation, 503 `retryAfter`, 429 →
  `RateLimitedError` with `retryAfter` from the header);
  `api/envelope.schema.test.ts` and `api/page.schema.test.ts` (valid, missing fields, wrong
  types → `UnexpectedResponseError`); `http/page-mapper.test.ts`;
  `api/core-schema.test.ts` (regeneration equals the committed file; fails if the core doc is
  missing).
- **BFF** (`node` environment, fake `fetch`/clock) —
  `tests/server/bff/csrf-guard.test.ts` (same origin + header passes; foreign/`null` origin,
  missing header, `Sec-Fetch-Site: cross-site` fail; GET passes; `APP_ORIGIN` override);
  `session-cookies.test.ts` (attributes, `Secure` toggle, `Max-Age`, deletion);
  `refresh-coordinator.test.ts` (two concurrent calls → one core call, same result; a call 10 s
  later reuses the result; after 30 s calls core again; failures not cached; different tokens
  independent; no token in thrown errors; a 429 keeps the cookies and passes `Retry-After`);
  `client-ip.test.ts` (right-most `X-Forwarded-For` entry wins over spoofed left-most ones,
  `x-real-ip` fallback, none → header omitted; every core call carries it);
  `session.test.ts` (fresh access used; near-expiry or missing access → refresh; no refresh
  cookie → none);
  `auth-handlers.test.ts` (login/register set both cookies, body has `user` and **no token
  anywhere**; core errors passed through without cookies; 502 when unreachable; CSRF failure →
  403 and core not called; logout calls core with the refresh token, deletes cookies even when
  core fails);
  `core-proxy.test.ts` (path/query mapping and encoding; `auth/*`, `..` → 404 without calling
  core; no session → 401 + deletion; bearer from the session, browser `Cookie`/
  `Authorization` not forwarded; proactive refresh sets cookies on the response; core 401 on
  GET → one refresh + retry; on POST → no retry, 401, cookies deleted; streamed POST body and
  multipart content type kept; SSE body passed as a stream before upstream closes; network
  error → 502; abort signal passed);
  `content-security-policy.test.ts` (nonce present, no `unsafe-inline` in `script-src`,
  `unsafe-eval` only in dev); `tests/proxy.test.ts` (redirects with `next`, lets `/login`
  through, bounces `/login` with a session, ignores `/bff/*` and `/_next/*`, sets CSP with a
  different nonce per request).
- **Auth feature** — `domain/validation/register.schema.test.ts`, `login.schema.test.ts`
  (each rule and boundary: 7/8/256/257 code points, an emoji counts as one, email trimmed and
  lowercased, blank name; keys, not text); `application/use-cases/*.test.ts` (fake
  repository: invalid input stops before it; success returns the user; errors propagate);
  `infrastructure/api/user.response.test.ts` + `mappers/user.mapper.test.ts` (full DTO →
  `User`; missing `id`/`email` → `UnexpectedResponseError`);
  `infrastructure/repositories/auth.repository.impl.test.ts` (paths, bodies, credentials
  context); `presentation/view-models/use-login.view-model.test.ts` (and register,
  current-user, logout: field errors without calling the use case; `isSubmitting`; 401 → root
  error key; 409 → email field error; 429 → `errors.tooManyAttempts` with the minutes and
  submit disabled until `retryAfter` passes (fake timers); success sets `['me']` and navigates with a safe `next`,
  `/` for `//evil.example`, `https://evil.example`, `/\evil`; logout clears and navigates even
  on failure); `presentation/components/login-view.test.tsx`, `register-view.test.tsx`,
  `user-menu.test.tsx`, `password-field.test.tsx` (labelled fields, errors as accessible
  descriptions, summary is an `alert` and gets focus, toggle name and `aria-pressed`,
  keyboard-only submit, expired banner text from the messages).
- **Shared presentation** — `errors/error-message-key.test.ts` (a key for every kind, and every
  key exists in `pt-BR.json`); `forms/map-server-error.test.ts`; `forms/form-text-field.test.tsx`;
  `forms/form-error-summary.test.tsx` (links move focus to fields); `query/query-client.test.ts`
  (no retry on 4xx; `SessionExpiredError` in a query and a mutation calls the handler once);
  `hooks/use-route-focus.test.tsx`; `components/app-shell-view.test.tsx` (landmarks, skip link,
  `aria-current`); `bottom-nav.test.tsx` and `more-sheet.test.tsx` (≤ 5 items, extra ones under
  "Mais", sheet focus trap and restore); `theme-toggle.test.tsx` (radio group, persisted
  choice); `live-region.test.tsx`; state components;
  `tests/features/home/presentation/components/home-view.test.tsx`.
- **i18n** — `tests/i18n/messages.test.ts`: `pt-BR.json` parses as ICU, no empty strings.

### 8.3 Playwright (`front/e2e/`, projects `mobile` and `desktop`, ADR 0029/0030)
Fixtures: `e2e/fixtures/users.ts` (unique `e2e-<uuid>@example.test`, register through the UI
or core's API), `e2e/fixtures/axe.ts` (`expectNoA11yViolations(page)`, tags `wcag2a`,
`wcag2aa`, `wcag21a`, `wcag21aa`, `wcag22aa`), run in light and dark. Core runs with
`JWT_TTL=20s` (expiry and refresh exercised quickly), `RATE_LIMIT_*=10000/1m` (every test
registers from 127.0.0.1; no spec trips a limit, ADR 0034) and `TRUSTED_PROXIES=127.0.0.1,::1`.
- `auth/register.spec.ts` — register → home greets by first name; both cookies `httpOnly`
  (`context.cookies()`), `document.cookie` has neither, no response body seen by the page
  contains `token`/`refreshToken`; same email → the taken message on the email field;
  client validation messages; axe on the empty and errored form.
- `auth/login.spec.ts` — login → home; wrong password → message announced (`role=alert`);
  `?next=/` honoured, `?next=//evil.example` → `/`; keyboard-only login with visible focus; axe.
- `auth/guard.spec.ts` — `/` without session → `/login?next=%2F`; `/login` with session → `/`.
- `auth/refresh.spec.ts` — after the access token expires (wait past `JWT_TTL`), navigating
  still works and the `et_refresh` cookie value changed (rotation); several parallel requests
  at expiry (open two tabs and reload both) keep the session (single-flight).
- `auth/logout.spec.ts` — logout → `/login`, cookies gone, Back → login; the old refresh token
  (captured from `context.cookies()` before logout) refused by core's `/auth/refresh` (401).
- `auth/session-expired.spec.ts` — garbage cookies → `/login?reason=expired` with the banner
  and cookies deleted; deleted account (log in through the UI, `DELETE /me` via core's API with
  its own login) → next navigation ends at the expired banner, and the refresh cookie no longer
  works (ADR 0025/0031 through the front).
- `bff/proxy.spec.ts` (API level) — `/bff/core/auth/login` → 404; POST `/bff/core/me` with
  `Origin: https://evil.example` → 403; POST without `X-CSRF-Protection` → 403;
  `/bff/core/me` without cookies → 401 envelope; with cookies → user.
- `security/headers.spec.ts` — pages carry a CSP with a nonce and no inline-script allowance;
  `nosniff`, `Referrer-Policy`, `frame-ancestors 'none'`; no CSP violations reported in the
  console on login, register and home.
- `shell/layout.spec.ts` — mobile: bottom nav, no sidebar, no horizontal scroll at 360px and
  320px, touch targets ≥ 44px; desktop: sidebar; skip link is the first Tab stop; reduced
  motion; theme toggle persists across reload; axe on home and 404 in both themes.

## 9. Verification

```bash
# once, from the repo root
docker compose up -d postgres
docker compose exec postgres createdb -U expenses expenses_e2e   # existing volumes only (B1)

# core (C1)
cd core && go build ./... && go vet ./... && go test ./...      # with TEST_DATABASE_URL set
go generate ./internal/presentation/docs/... && git diff --exit-code internal/presentation/docs

# front, from front/
pnpm install
pnpm api:types && git diff --exit-code src/shared/infrastructure/api/core-schema.d.ts
pnpm lint && pnpm typecheck && pnpm test && pnpm build
pnpm exec playwright install chromium         # once
pnpm e2e                                       # starts core (:8081, expenses_e2e, JWT_TTL=20s) and next start (:3100)
```

**Smoke test** (tester; print statuses only, never cookies or tokens): core on :8080 and
`pnpm dev` on :3000. At a 360px viewport: register → home; reload → still logged in; DevTools:
both cookies `HttpOnly`, no token in storage or any response body; wait past `JWT_TTL` (set it
short) → navigation still works; log out → login page, and the captured refresh token gets 401
from core; wrong password → message; delete the account via core's API → next navigation lands
on the expired banner; stop core → an action shows the unavailable message, not a crash; curl a
POST to `/bff/core/me` with a foreign `Origin` → 403; curl core with a `text/plain` body → 415,
with 2 MiB of JSON → 413; check core's response headers (`nosniff`, `no-store`); Swagger UI
404 with the default config; with core restarted on low limits (`RATE_LIMIT_LOGIN_EMAIL=3/1m`)
four wrong passwords in the UI → the "too many attempts" message with the wait, announced,
and a 429 with `Retry-After` from curl; a curl to core with a forged `X-Forwarded-For` from a
non-trusted address doesn't change the bucket. Manual a11y
pass: keyboard only through every screen, VoiceOver (macOS/iOS) reads labels, errors and the
banner, 200% zoom without loss, both themes.

## 10. Risks

- HeroUI v3 and next-intl 4 are recent; APIs must come from their current docs.
- The refresh single-flight lives in one BFF process (ADR 0026); two instances need a shared
  store first.
- Expired refresh-token rows of active users accumulate until a cleanup command exists
  (ADR 0031); small, not urgent.
- Streaming request bodies through the proxy needs `duplex: "half"`; the multipart upload is
  only exercised in F6 (unit-tested now with a fake).
- The nonce CSP makes every page dynamic; if a HeroUI or next-themes inline script lacks the
  nonce, the CSP E2E spec catches it.
- Rate limits are per process and reset on restart (ADR 0034); the per-email limit lets an
  attacker who knows an email delay that user's login for one window (bounded, documented).
- The BFF's client-IP extraction depends on what Next's server or the fronting proxy appends;
  a wrong choice either groups users into one bucket or lets clients pick their bucket — the
  developer verifies it and the tester checks it.

## 11. Review 1 — back-end (B1, C1a–C1d), 2026-12-09

Result: **not approved yet — one blocker.** Everything else in the refresh flow, erasure and
purge coverage, hardening, configuration and OpenAPI matches the plan and the ADRs.

**Test integrity.** Existing test files only gained new functions, except the approved D1
edits. In `tests/internal/application/user/helpers_test.go`, the extra fixture fields
(`tokens`, `clock`, `refresh`, `logout`), the TTL constants and the `clock` type are
**accepted as additive support code**: no existing case or assertion changed. Test-first
order couldn't be shown for the `LoginUser` limiter cases and the refresh/logout HTTP tests.
They assert behavior that doesn't exist without the new code, so this is recorded as a
process note, not a finding.

**Fixes for the back-end developer:**
- **Blocker R1 — the limits can be exceeded under concurrency.** `Check` and `Record` are
  separate critical sections. In `LoginUser` (`login_user.go:37` / `:69`) the failure is
  recorded only after the Argon2 comparison, so N parallel requests for one email all pass
  `Check`: an attacker spread over many IPs gets up to 20 guesses per IP (the per-IP limit)
  instead of 5 per email in total, which defeats the point of the per-email limit (ADR 0034).
  The middleware has the same gap, narrower (`rate_limit.go:22-26`).
  - Fix: add an atomic `Take(key) (retryAfter, allowed)` (check and count under one lock) to
    `application.AttemptLimiter` and `FixedWindow`. The middleware uses `Take`. `LoginUser`
    calls `Take` before hashing and `Release(key)` (a new method that gives one attempt back)
    when the login succeeds, so only failures count.
  - Tests (new): N goroutines on one key allow exactly `Limit`; a concurrent login burst on
    one email yields exactly 5 `ErrInvalidCredentials` and the rest 429.
- **Important R2 — eviction cost when the map is full** (`fixed_window.go:79-101`). Once
  `MaxKeys` keys are live, every new key scans the whole map and sorts up to 100 000 keys
  while holding the global lock, which serializes every login. Fix: when full, evict a batch
  (e.g. the oldest 10%, or every expired key plus the oldest batch) so the cost is paid once
  per batch, or keep keys in an insertion-ordered list. Add a test that eviction runs once per
  batch.
- **Nit R3 — empty `refreshToken` answers 400 in the controller** (`user_controller.go:70`,
  `:84`). CLAUDE.md says missing fields reach the use case. Prefer to let it flow: an empty
  token hashes to nothing known, so refresh gives the same 401 as every other failure and
  logout gives 204. Optional; if kept, CLAUDE.md already documents it.
- **Nit R4 — test placement.** `TestRefreshSessionReuseRevocationIsCommitted` tests
  `user.RefreshSession` but sits in `persistence/refresh_token_repository_test.go`. Move it to
  its own integration file in the same directory (e.g. `refresh_session_integration_test.go`)
  and add a header comment saying why.
- **Nit R5 — repeated middleware.** The upload group (`routes.go:176`) repeats the auth
  middlewares of `authed`. Add a comment, or a small `authMiddlewares(deps)` helper, so the
  two can't drift.
- **Nit R6 — two clocks for the access expiry.** `ExpiresAt` (`issuer.go:77`) is computed
  apart from the JWT's own `exp`. Today they agree to the second; letting `TokenIssuer` return
  the expiry would remove the duplication. Optional.
- **Info R7 — race between `DELETE /me` and a refresh.** A refresh racing an erasure can
  deadlock: the erasure holds the users row and waits for the token row, while the refresh
  holds the token row and needs a key-share lock on users for the successor. Postgres aborts
  one of them; if it aborts the erasure, the user retries. No change needed now.

Verified: `go build`, `go vet`, and `go test -short ./...` with `TEST_DATABASE_URL` all pass;
the persistence, ratelimit and refresh tests also pass with `-race`.

### 11.1 Re-review — 2026-12-09: **back-end approved**

- **R1 fixed.** The port is now `Take` (check and count under one lock; a blocked `Take`
  counts nothing) plus `Release` (a no-op for an unknown key or an expired window).
  `RateLimitByIP` only calls `Take`. `LoginUser` calls `Take` before the lookup and the hash,
  and releases on success or on an internal error, so only failures stay counted. Unknown
  emails keep their attempt counted. New tests prove exact limits under concurrency: 200
  goroutines → 5 allowed, and a burst of 100 logins → 5 invalid + 95 429. The limiter tests are
  new files of this phase (not in HEAD), so migrating them to `Take`/`Release` touched no
  existing test. Accepted side effect: while an email's limit is used up, even the right
  password gets 429 until the window ends (ADR 0034, bounded).
- **R2 fixed.** At the bound, `makeRoom` sweeps the expired windows and then drops the oldest
  10% of `MaxKeys` in one batch, so the sort runs once per `MaxKeys/10` new keys.
- **R4 fixed** (`refresh_session_integration_test.go`). **R5 fixed** (`requireSession(deps)`).
- **R3 kept** (400 for an empty token): the developer's call, documented in CLAUDE.md;
  accepted. **R6 dropped**: it was optional and would have needed edits to existing tests
  (`jwt_test.go`, `fakeTokens`); accepted.
- Test integrity re-checked against HEAD. The only removed lines in existing test files are
  the two approved D1b constructor lines in `helpers_test.go`; the `testsupport/server.go`
  lines replaced are support code, not test cases. Everything else is additions.
- `go build`, `go vet` and `go test -race -short -count=1 ./...` (with `TEST_DATABASE_URL`):
  all packages pass. The contract is unchanged since review 1.
- Before the commit, the tester should run `go generate ./internal/presentation/docs/...`
  followed by `git diff --exit-code`, as section 9 says.

## 12. Review 2 — front-end F1, 2026-12-09

Result: **not approved yet — one blocker (B1).** Everything else (layering, the BFF, zod at
the boundary, next-intl, mobile-first and accessibility, test coverage) matches sections 6 and
8 and ADRs 0017 and 0026–0034. B1 is a small fix with a test. R1 and R2 are hardening fixes for
the same loop, and the rest are nits. After B1 is fixed, a short re-review covers only
`core-proxy.ts` and its test, then the tester pass follows.

**Test integrity.** `front/` is new. The only test deleted is the Angular `app.spec.ts`
(deletion approved by the user, Q6). The adjustments made after first runs don't weaken any
intent:
- `waitFor` on focus restore: React Aria restores focus asynchronously.
- `aria-busy` asserted on the form: matches deviation 4.
- `vi.waitFor` on the logout redirect.
- The theme test clicks the label (see N4).

**Checked:**
- Layers enforced by ESLint `no-restricted-imports`; use cases go through repository
  interfaces and the DI container; Views have no logic and no literal text.
- Tokens only in httpOnly cookies; no token in bodies, storage or `document.cookie`.
- Refresh is single-flight with a 30 s result cache; failures aren't cached; 429/5xx keep the
  cookies.
- CSRF guard on every unsafe `/bff/*` route, including auth.
- Nonce CSP per request, plus the static security headers.
- `safeNext` rejects `//`, `/\` and control characters.
- The proxy streams request and response bodies (`duplex: 'half'`, abort signal), refuses
  literal `auth/*` and dot segments (but see B1), and answers 502/401 envelopes.
- Money as bigint cents, never floats; dates built with `Date.UTC` only.
- The drift test fails, never skips, when core's doc is missing.

**Findings:**
- **Blocker B1 — `auth/*` is reachable through the proxy with an encoded slash.**
  `validSegments` (`src/server/bff/core-proxy.ts:16-22`) checks the decoded segments. Next
  splits the catch-all on `/` and then runs `decodeURIComponent` on each piece
  (`next/dist/shared/lib/router/utils/route-matcher.js`). So `POST /bff/core/auth%2Flogin`
  arrives as the single segment `auth/login`. It isn't equal to `auth`, so it passes, and it is
  re-encoded to `/api/v1/auth%2Flogin`. Go's `net/http` decodes that to the path
  `/api/v1/auth/login`, and Gin routes on the decoded path (core sets neither `UseRawPath` nor
  `UnescapePathValues`). Core answers with the access and refresh tokens **in the body**, and
  the proxy hands that body to JavaScript. That breaks ADR 0026's invariant that no token ever
  reaches JS: an injected script that knows or phishes a password, or that registers an
  account, gets bearer tokens it can use outside the browser. `auth%2Frefresh` and
  `auth%2Flogout` reach core the same way. Found by reading the code and not run end to end,
  so the new test must prove it.
  - Fix: refuse any segment containing `/`, `\` or `%`. Better still, also refuse a path whose
    `segments.join('/')` lower-cased starts with `auth/` or equals `auth`.
  - Tests in `tests/server/bff/core-proxy.test.ts`: `['auth/login']`, `['AUTH/refresh']`,
    `['x/../auth/login']` and `['me\\x']` → 404 without calling core.
  - E2E in `e2e/bff/proxy.spec.ts`: `POST /bff/core/auth%2Flogin` with valid credentials and
    the CSRF headers → 404.
- **Important R1 — unbounded auth bodies.** `auth-handlers.ts:25` buffers the whole request
  (`request.text()`) before core's 1 MiB cap applies. A non-browser client can forge `Origin`
  and the header, so the CSRF guard doesn't stop it.
  - Fix: refuse `Content-Length` over 16 KiB with a 413 `payload_too_large` envelope, and cap
  the read for chunked bodies.
  - Test both cases.
- **Important R2 — client IP behind `next start`.** Next 16 sets `X-Forwarded-For` only when
  it is absent, so with `next start` exposed directly a client chooses its own per-IP bucket.
  The per-email limit (atomic) still protects passwords; register and refresh limits can be
  dodged. A BFF route handler can't see the socket address, so the BFF can't fix this alone.
  No user decision is needed now (nothing is deployed). Do now:
  - **Front:** document the deployment requirement in `front/.env.example` and CLAUDE.md: run
    behind a reverse proxy that **overwrites** `X-Forwarded-For` (or sets `X-Real-IP`).
  - **Front:** add `CLIENT_IP_HEADER` (default `x-forwarded-for` right-most; e.g. `x-real-ip`
    when the proxy sets it) to `client-ip.ts`, with a test.
  - **SE:** when a deployment target is chosen, write a new ADR (deployment topology),
    referencing ADR 0034.
- **Nit N1:** `handleLogout` (`auth-handlers.ts` ~line 60) doesn't evict the coordinator's
  30 s cached result for that refresh token. A request carrying the old cookie in that window
  would still get the cached access token (valid up to 15 min). Add
  `coordinator.forget(refreshToken)` on logout.
- **Nit N2:** the comment at `core-auth-client.ts:9` is stale ("Handwritten … until core's
  regenerated OpenAPI doc lands"). The check against the generated types is in place; update
  the comment.
- **Nit N3:** the file-wide `eslint-disable react-hooks/refs` (`login-view.tsx:1`,
  `register-view.tsx:1`). Narrow it to the lines that need it, or keep `form.control` access
  inside `FormTextField`/`PasswordField` so the Views don't trip the rule.
- **Nit N4:** `e2e/shell/layout.spec.ts:83` uses `locator('label', {hasText: 'Escuro'})`.
  Prefer `getByRole('radio', {name: 'Escuro'}).check()` (Playwright clicks the label itself),
  following the "query by role" rule.
- **Nit N5:** pnpm left the `sharp` and `@parcel/watcher` build scripts unapproved. Keep them
  unapproved (`sharp` only serves `next/image` optimization, unused; the watcher has a JS
  fallback) and make that explicit with `"pnpm": {"ignoredBuiltDependencies": ["sharp",
  "@parcel/watcher"]}` in `package.json`, so the warning is a recorded decision. Approving
  install scripts would need the plan.

**Deviations — rulings:**
1. **Theme tokens overridden** (`globals.css`: `--muted`, `--accent`, `--accent-foreground`,
   `--danger`): **accepted.** ADR 0030's 4.5:1 contrast requirement (the user's) takes
   precedence over "HeroUI default palette". The fix is minimal when it keeps HeroUI's hues
   and only changes lightness; the developer should confirm that for `--accent` and the
   others, and extend the CSS comment, which only mentions muted text, to say why each token
   changed. Tell the user in the final summary.
2. **Account menu as Popover + dialog, not `role=menu`:** accepted. A radio group isn't a valid
   child of a menu; the dialog has focus management and is axe-clean.
3. **eslint-disable:** see N3.
4. **`aria-busy` on the form:** accepted.
5. **The `et:session-expired` window event** bridging the query cache to the router: accepted.
   A ref to the router would also work.
6. **ThemeToggle renders after mount:** accepted; this is the standard way to avoid a
   next-themes hydration mismatch.
7. **`deps.ts` (type) + `bff-deps.ts` (composition root):** accepted.
8. **E2E starts core with `go run`:** as planned (ADR 0029).

**Commands run (read-only):** `pnpm lint` and `pnpm typecheck` were clean; `pnpm test` gave 49
files and 324 tests passing. Playwright wasn't re-run in this review; the tester runs it.

### 12.1 Re-review, 2026-12-09

Result: **F1 approved**: no blockers are left.

**Fixes:**
- **B1, fixed and proven:**
  - New unit cases (`auth/login`, `AUTH/refresh`, `x/../auth/login`, `me\x`, `auth%2Flogin`,
    `me%2e%2e`) failed against the old code; they called core.
  - The E2E `POST /bff/core/auth%2Flogin` got past the path check on the old build (401); it
    now gets 404.
  - `validSegments` (`core-proxy.ts:21-27`) now refuses:
    - empty segments, `.` and `..`;
    - segments containing `/`, `\` or `%`;
    - any lower-cased joined path that is `auth` or starts with `auth/`.
- **R1, fixed:** `readLimitedBody` (`auth-handlers.ts:19-37`) caps auth bodies at 16 KiB.
  - A declared `Content-Length` over the cap is refused before reading.
  - The streaming read counts bytes and cancels the reader once over the cap.
  - Either way the answer is a 413 `payload_too_large` envelope.
- **R2, done:** `CLIENT_IP_HEADER` is read in `bff-config`, and every `clientIp` call site
  uses it (auth handlers, session, proxy).
  - The client IP is the right-most entry of that header.
  - The `x-real-ip` fallback only applies to the default header, which is right: a custom
    header shouldn't silently fall back.
  - The deployment requirement is documented in `.env.example` and CLAUDE.md.
  - The deployment-topology ADR stays pending until a target is chosen.
- **Nits:**
  - N1: `forget()` is called on logout.
  - N2: the stale comment is fixed.
  - N3: the rule is now disabled around the returned JSX only. That is acceptable; a reason on
    the disable line would be nice but isn't required.
  - N5: `ignoredBuiltDependencies` is set.
  - Colours: HeroUI's hue and chroma are kept and only lightness changes, with the contrast
    documented per token.

**Test adjustments to the developer's own tests (this phase), ruled acceptable:**
1. `core-proxy.test.ts` encoding case: the input `'a b/c'` became `'a b'` and `'ç'`. B1 now
   refuses `/` on purpose; the case still checks that segments are percent-encoded, and
   refusing `/` is covered by the new B1 cases.
2. The `clientIpHeader` field added to the fixture is additive.
3. N4: HeroUI hides the native radio input, so `.check()` can't act on it. The test clicks the
   option's text inside `getByRole('radiogroup', {name: 'Tema'})` and then asserts the radio
   is checked by role, so it is still scoped and asserted by role.

**Commands run (read-only):** `pnpm lint` and `pnpm typecheck` were clean, and `pnpm test`
passed: 50 files, 340 tests. I didn't re-run Playwright; the developer reports 71 passed,
5 skipped (project-scoped skips) and 0 failed.

### 12.2 Review of the theme-toggle bug fix, 2026-12-10

The user reported that the theme radio stayed on "Sistema" with the OS in dark mode.
Result: **approved** — no blocker and no important finding; nits only.

**Root causes, confirmed:**
1. **Click target.** `Radio.Control` was a sibling of `Radio.Content`, the `<label>` that
   holds the hidden input, so clicking the circle did nothing. It is now nested inside
   (`theme-toggle.tsx`), with `min-h-11` on the root and the content.
2. **Dark variant.** HeroUI's `dark` variant
   (`node_modules/@heroui/styles/dist/variants/index.css:82-96`) falls back to
   `prefers-color-scheme: dark` when the element isn't `.dark`.
   - The new `@custom-variant dark` (class or `data-theme` only) is correct, because
     next-themes always resolves "Sistema" to a class.
   - `color-scheme` on `html.light`/`html.dark` makes native controls follow the choice.
   - The comment in `globals.css` explains both.

**Test integrity.** No existing test changed: `layout.spec.ts:84` is the N4 version approved in
12.1. The new tests are a Vitest case and `e2e/shell/theme.spec.ts`. The click and
touch-target specs failed first. The "explicit choice wins" specs also pass on the old CSS (the
override is defensive), which the developer reported.

**Robustness of the spec's helpers — no flakiness or false positive that matters:**
- **`stableBox`:** two equal readings 100 ms apart, at most 2 s, and it throws if the box
  never settles. Combined with `reducedMotion: 'reduce'`, it is safe.
- **Size polls:** a height poll `>= 44` can't pass falsely, because the real size only grows
  to its final value.
- **`lab()` → canvas → sRGB:** works in Chromium. If the colour failed to parse, `fillStyle`
  would stay `#000` and give a false "dark". Every test also asserts light at some point,
  where a parse failure would fail, so a broken conversion can't go unnoticed. The 200/60
  luminance thresholds leave a wide margin.

**Nits** (optional, for the next pass that touches the spec):
- **N1** — `theme.spec.ts` touch-target test measures the `[data-slot="radio"]` root. The
  clickable area is `Radio.Content` (the label). Measure `radio-content` instead, or both, so
  a later change can't keep the root at 44px while shrinking the label.
- **N2** — `expect.poll(width).toBe(16)` ties the test to HeroUI's circle size; `stableBox`
  already covers the settling. Drop it, or use `> 0`.
- **N3** — `appearance()`: set a sentinel `fillStyle` (e.g. `#ff00ff`) before the computed
  colour and fail if it is still there, so a parse failure is explicit.
- **N4** — "honours the stored choice on first paint" polls, so it checks the load, not the
  first frame. Rename it, or read the `html` class before any wait.
- **N5** — the Vitest structure case uses `querySelector('[data-slot="radio-control"]')`.
  This is acceptable, because jsdom has no layout and the real click is covered in E2E.

**Commands run (read-only):** `pnpm test` passed: 341 tests. I didn't re-run Playwright; the
developer reports 87 passed, 5 skipped and 0 failed, with the theme spec run 3×.

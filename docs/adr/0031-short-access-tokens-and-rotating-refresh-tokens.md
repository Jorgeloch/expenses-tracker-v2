# 0031. Short-lived access tokens and rotating, revocable refresh tokens

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
ADR 0006 issues one stateless JWT that lives `JWT_TTL` (24 h by default); there is no way to
end a session before it expires except deleting the account (ADR 0025), and after 24 h the
user must type the password again. The front keeps tokens in httpOnly cookies behind a BFF
(ADR 0026). The user asked for refresh tokens.

## Decision
This extends ADR 0006 (access tokens stay HS256 JWTs checked by `RequireAuth` and
`RequireActiveUser`).

- **Access token**: same JWT, default `JWT_TTL` lowered to **15 min**.
- **Refresh token**: 32 random bytes (`crypto/rand`), base64url, opaque. Only its **SHA-256
  hash** is stored (high-entropy secrets need no slow hash), in a new `refresh_tokens` table:
  `id`, `user_id`, `family_id` (one per login), `token_hash` (unique over all rows, revoked or
  not, so a reused token is always found), `expires_at`, `family_expires_at`, `used_at`,
  `revoked_at`, plus the audit columns (ADR 0005).
- **Lifetimes** (user's choice, env-configurable): each token expires `REFRESH_IDLE_TTL`
  (default **1 day**, `24h`) after it is issued, never after its family's
  `family_expires_at` = login + `REFRESH_MAX_TTL` (default **7 days**, `168h`). So a user
  idle for a day, or logged in for a week, types the password again.
  After that the user logs in again.
- **Endpoints** (public, no bearer; login, register and refresh are rate-limited, ADR 0034):
  - `POST /auth/login` and `POST /auth/register` also return `refreshToken`, `expiresAt`
    (access) and `refreshExpiresAt` — additive to the existing response.
  - `POST /auth/refresh {refreshToken}` → 200 `{token, expiresAt, refreshToken,
    refreshExpiresAt}`. In one transaction it locks the row by hash (`FOR UPDATE`), checks it
    is unused, unrevoked, unexpired and that the user is active, marks it used and stores its
    successor in the same family. Any failure is the same 401 (`invalid refresh token`).
  - `POST /auth/logout {refreshToken}` → 204: revokes the token's whole family; an unknown or
    already revoked token is also 204 (idempotent, no oracle).
- **Reuse detection**: presenting a token that was already used or revoked revokes its whole
  family (committed even though the call answers 401) — a stolen token used after the real
  client rotated it ends both sessions.
- **Erasure and purge** (ADR 0024): `DELETE /me` revokes and soft-deletes every refresh token
  of the user in the same transaction (an `erasure` entry: `revoked_at = COALESCE(revoked_at,
  now())`); the purge hard-deletes them first. `TestAccountDataCoversEveryTable` covers the
  table.
- The use cases put the user in the context (`actor.WithUser`) before writing, so the audit
  columns are filled on the unauthenticated routes too.

## Alternatives considered
- **Long-lived access tokens only** (today) — no logout, no revocation short of deleting the
  account.
- **Refresh tokens as JWTs** — can't be revoked without storing them anyway.
- **Argon2 for the refresh-token hash** — slow by design, needless for 256-bit random secrets.
- **A grace window in core for concurrent refreshes** — needs the plaintext successor or a
  deterministic derivation; the BFF's single-flight (ADR 0026) solves it where it happens.
- **Sliding sessions without a maximum** — a stolen token could be kept alive forever.

## Consequences
- A new migration and table, a repository, an opaque-token port, two public routes and an
  additive change to the login/register responses; the OpenAPI doc is regenerated.
- One more row per login and per refresh; expired rows of active users accumulate until a
  cleanup command exists (not in this change).
- The BFF must refresh single-flight (ADR 0026); two clients refreshing the same token at
  once lose the session by design.
- Logging out ends a session for real; deleting the account ends all of them.

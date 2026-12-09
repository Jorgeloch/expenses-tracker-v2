# 0006. JWT + Argon2id auth, user-scoped data, 404 for others' data

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
A multi-user API where no user may ever see or probe another user's data.

## Decision
Email + password login issuing a JWT; passwords hashed with Argon2id (RFC 9106 parameters, PHC
format, parameters read from the hash). The auth middleware puts the user ID in the context
(`actor.WithUser`); every repository method takes the user ID and filters by it. Another user's
resource, or a malformed ID in the path, answers 404 — never 403.

## Alternatives considered
- Sessions with cookies — the API is consumed by a separate front-end; JWT is simpler here.
- bcrypt — Argon2id is the current recommendation.

## Consequences
Every new repository and use case must be user-scoped, and tests must check cross-user access.

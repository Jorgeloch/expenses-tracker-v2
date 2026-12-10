# 0025. Reject the tokens of deleted accounts on every authenticated route

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
ADR 0006 issues stateless JWTs (24 h by default). `RequireAuth` checks only the signature and
expiry; only the `user` module checks that the account still exists. After `DELETE /me`, the
same token can still read and write data under the deleted account until it expires, and what
it creates escapes the erasure (ADR 0024).

## Decision
This extends ADR 0006. A second middleware, `shared.RequireActiveUser`, runs after
`RequireAuth` on every authenticated route. It calls the use case `user.CheckActiveUser`
(one primary-key lookup of a live user) and answers 401 with the usual envelope when the
account is gone. `RequireAuth` doesn't change.

## Alternatives considered
- A shorter `JWT_TTL`: narrows the window, doesn't close it.
- A token denylist or token versions: extra state and a lookup anyway.
- Checking the user in every use case: dozens of places to remember.
- Checking inside `RequireAuth`: the verifier has no context or repository, and its tests would
  change.

## Consequences
- One extra indexed query per authenticated request.
- Tests that mint a token for a user that doesn't exist get 401; tests must log in through a
  registered user (they already do).
- Later account states (e.g. suspended) can reuse the same check.

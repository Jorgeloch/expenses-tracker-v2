# 0005. Audit columns and soft delete on every table

- **Status:** Accepted (LGPD part amended by [0024](0024-account-erasure-scrub-soft-delete-and-purge.md))
- **Date:** 2026-12-08

## Context
Financial records must be auditable: who created, changed or deleted what, and deletions must
be recoverable.

## Decision
Every model embeds `AuditModel` (`created_at/by`, `updated_at/by`, `deleted_at/by`). GORM
callbacks fill the `*_by` columns from the actor in the context. Every delete goes through
`SoftDelete`; cascades happen in the use case, in the same transaction. Uniqueness rules are
partial indexes `WHERE deleted_at IS NULL`. LGPD: `DELETE /me` anonymizes personal data and
soft-deletes the account.

## Alternatives considered
- Hard deletes with FK cascades — no audit trail, no recovery.
- A separate audit log table — more moving parts for the same need.

## Consequences
Repositories must use `conn(ctx, db)` so callbacks see the actor and transactions. Queries
skip deleted rows automatically; reading them needs `Unscoped()`.

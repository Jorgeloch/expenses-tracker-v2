# 0024. Account erasure: scrub and soft-delete everything the user owns; purge later

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
ADR 0005 says `DELETE /me` "anonymizes personal data and soft-deletes the account". The code
only does that to the `users` row: every bank account, card, expense, income, series,
override, invoice import (with lines copied from real statements), tag (person tags hold
third parties' names), rule and assignment of a deleted account stays **live**. Rows deleted
before the account was closed also keep their text. After the users row is anonymized, what
remains is keyed by the user's UUID: pseudonymous, which the LGPD still treats as personal
data. ADR 0005 also requires every delete to be soft, with `deleted_by` recorded.

## Decision
This amends the LGPD sentence of ADR 0005; the rest of 0005 stands.
- **One port** `repository.IAccountDataRepository` reaches every row a user owns in every
  table. Its persistence implementation is the single place that lists the tables; a guard
  test compares it with `persistence.Models()`.
- **Erase** (on `DELETE /me`, in the same transaction as the user's anonymization and soft
  delete): every row the user owns, live or already deleted, is soft-deleted (earlier
  deletions keep their `deleted_at`/`deleted_by`) and its free text is scrubbed to fixed
  placeholders (`''`, `'0000'` for card digits, `'erased'` where a name can't be empty, NULL
  for statement card digits). Non-identifying numbers (amounts, dates, bank, days, statuses)
  stay until the purge. Erase is idempotent, locks the user row first, and erases imports
  before their rows; the import repository saves status and rows atomically, so a running
  import job can't write rows back after the erasure.
- **Purge**: an operator command (`cmd/accounts purge -older-than <duration>`; the flag is
  required, there is no default and no scheduler) hard-deletes, in foreign-key order,
  every row of accounts soft-deleted before a cutoff the operator gives, one account per
  transaction. It is the **only** hard delete in the system. An `erase-deleted` command
  re-runs the erasure on every deleted account (backfill and safety net).

## Alternatives considered
- Hard delete everything in the request: simplest, but a second deletion model in the request
  path and no audit trail at all.
- Soft-delete without scrubbing: third parties' names and statement lines stay readable.
- One `EraseByUser` method per repository: the policy spread over 13 repositories and 13
  fakes, easy to forget for a new table.
- A goose data migration for the backfill: a second copy of the scrub rules in SQL.
- Keeping the soft-deleted numbers forever: pseudonymous personal data with no retention
  reason.

## Consequences
- Every new table that holds user data must be added to the erasure (and purge order); the
  guard test fails until it is.
- Erased data can't be recovered (the soft delete of an erased account is for the audit trail,
  not for undo).
- A request that passed authentication just before the erasure committed can still insert a
  live row; `erase-deleted` and the purge remove it.
- When accepted, ADR 0005's status line notes "LGPD part amended by 0024".
- Backups and the database WAL keep old values until they rotate; out of scope here.

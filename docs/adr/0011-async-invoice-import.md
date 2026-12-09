# 0011. Asynchronous invoice import with preview and confirm

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
Parsing a PDF takes seconds; the user must see progress and approve what gets added, and
re-importing a bill must not duplicate anything.

## Decision
Upload answers 202 with an execution ID; an in-memory worker pool runs the job (QUEUED →
EXTRACTING → PROCESSING → CONCLUDED/FAILED), saving and publishing each status; progress is
streamed with Server-Sent Events (`GET /imports/:id/events`) or polled. Processing infers the
competence and reconciles the rows against the stored installments and the occurrences of
recurring expenses charged to the account (count-based; subscriptions within ±3 days are
MATCHED, so they aren't added twice). The user confirms chosen rows in one transaction; status
transitions are validated so double confirmations fail with 409. Leftover imports are failed at
startup.

## Alternatives considered
- Synchronous upload — long requests, no progress.
- A persistent queue (Redis, DB polling) — unnecessary at this scale; restart recovery is
  handled by failing interrupted imports.

## Consequences
The queue and progress hub are per process. Scaling to several instances would need a shared
queue and hub (a new ADR).

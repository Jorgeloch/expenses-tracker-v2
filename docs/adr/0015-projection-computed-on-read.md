# 0015. Monthly projection computed on read

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
The user wants the current month's status, past months for charts and a short future horizon,
with a drill-down into each month.

## Decision
The projection is computed on each request from the whole history, never stored. Each item
counts once in the month its money moves (incomes and cash expenses by date, installments on
their bill, recurring occurrences by date or on the charging account's bill). `previousBalance`
of the first month is the net of everything before it, so pages of months are independent and
chain through `page.next`. The range defaults to the current month, goes back to the first
record and forward at most `MaxMonthsAhead` (11) months; months are flagged PAST/CURRENT/FUTURE.

## Alternatives considered
- Stored monthly snapshots — must be invalidated on every edit; premature at this scale.

## Consequences
Each request loads the full history. If that gets slow, snapshots can be added behind the same
API (a new ADR).

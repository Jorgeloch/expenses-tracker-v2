# 0022. Receivables and tag totals computed on read, over a shared history loader

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
Phase 4b adds "who owes me" (per person tag: what is due, what is upcoming, what was repaid)
and expense/income totals per tag. Both read the same history the projection reads
(expenses with installments, income and recurring expense series, overrides, accounts) plus
the tag assignments. ADR 0015 already computes the projection on read, and the code that
loads that history is an unexported `loader` inside `application/projection`; application
modules must not import each other (ADR 0003, ADR 0019).

The numbers must agree with the projection: an installment, an occurrence or an income must
fall in the same month in both, with overrides, skipped occurrences and refunds treated the
same way.

## Decision
- **Computed on read, never stored**, like the projection. No new table or migration.
- **One stream of items.** Receivables and tag totals are built from
  `service.ProjectionItems`, so each installment, occurrence and income has the same month
  (`Competence`), date, amount and refund flag as in the projection. New pure domain
  functions in `domain/service`: `ReceivableLines`, `SummarizeReceivables`, `ShareParts`
  (ADR 0023) and `TagTotals`. Recurring segments are mapped to their `SeriesID` to find their
  tags.
- **Shared loader.** The projection's loader moves to a non-module package
  `application/history` (`Loader{Accounts, Expenses, Incomes, RecurringExpenses, Overrides}`
  with `Load(ctx, userID, until) (service.ProjectionData, error)`), together with
  `MaxMonthsAhead` (11). `projection` keeps its use case fields and its exported
  `MaxMonthsAhead` (now `= history.MaxMonthsAhead`) and builds its items from the loader's
  data, so its behaviour and tests don't change. `receivable` and `report` use the loader
  through a `History history.Loader` field, as the item modules use `tagging.Tagger`.
- **Assignments by tag.** `ITagAssignmentRepository` gains
  `ListByTags(ctx, userID, tagIDs) ([]entity.TagAssignment, error)` (live assignments of the
  tags, every kind), served by the existing `tag_assignments_tag_idx`.
- **The projection doesn't change.** An expense paid for someone still leaves the account;
  the repayment is an income the user records (and tags with the person).
- **Time boundaries** (the user's answers to Q1, Q2 and Q7 of the plan):
  - an owed line on a bill (installment, or occurrence charged to an account) is **due** when
    its bill month is at most the current month; any other owed line (cash expense,
    occurrence not on an account) is due when its date is at most today; the rest is
    **upcoming**;
  - all remaining installments count as upcoming; recurring occurrences and recurring
    incomes count only up to the projection horizon (current month + `MaxMonthsAhead`);
  - a repayment counts in `repaid` once its date is at most today; later ones are listed as
    expected but not summed.

## Alternatives considered
- Stored receivable balances updated on every expense/income/tag change: many write paths
  (create, edit, split, override, tag, rule apply, import confirm) to keep in sync; premature
  at this scale (same reasoning as 0015).
- A separate expansion of installments and occurrences for receivables: duplicates the
  projection's rules (bills, overrides, refunds) and can drift from it.
- Importing `projection` from `receivable`: breaks the "modules don't import each other" rule.
- Loading only the tagged items (`ExpenseFilter.Tags`): faster, but the loader would need a
  second shape; can be added later behind the same API if loading gets slow.

## Consequences
- Each receivables/report request loads the whole history, like the projection. If it gets
  slow, snapshots or tag-filtered loading can come behind the same API (a new ADR).
- `projection` and the new modules share one loader: a change to what the projection loads
  changes receivables too, which is the intent.
- Open-ended recurring expenses only show upcoming debt inside the horizon, so `upcoming` is
  "within the next 11 months" for them; the API docs must say so.

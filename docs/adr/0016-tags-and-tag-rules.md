# 0016. Tags per item/series, person shares and tag rules

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
The user labels items freely and needs to track who owes them for expenses paid on their
cards for others (receivables, a later phase).

## Decision
- Tags are per user (names unique ignoring case); a **person** tag stands for someone who can
  owe money. Expenses are tagged one by one; incomes and recurring expenses **per series**
  (`SeriesID`), so splits keep their tags.
- A person tag on an expense can carry a **share**: a percentage (basis points) or a fixed
  amount; none means the whole amount. Shares can't exceed the amount in total.
- **Tag rules** (conditions: account, card, normalized description; actions: tags with
  shares; priority) run on create, in the import preview, and on demand (`apply`). They never
  run on edit. Rule tags the user removes are **dismissed** and never re-added; manual tags are
  never touched by rules.
- Deleting a tag removes it everywhere; rules left with no actions are disabled.
- Listings filter by `?tags=&tagMatch=any|all`.

## Alternatives considered
- Tags per series segment — splits would need copying and could diverge unexpectedly.
- Re-running rules on edit — surprising changes; `apply` is explicit.

## Consequences
Assignments live in one table with exactly one item column. Receivables and tag reports
(Phase 4b) read person tags and shares.

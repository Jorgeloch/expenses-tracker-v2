# 0021. Deleted rules leave MANUAL tags; every tag removed by hand is dismissed

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
ADR 0016 says rule tags the user removes are dismissed and that `apply` refreshes rule tags,
removing those no rule gives any more. Two cases were left open:
1. A rule is deleted (directly, or because its bank account or card was deleted). Its RULE
   tags would point to a deleted rule, and the next `apply` would strip them from every item,
   silently changing person shares that Phase 4b receivables read.
2. The user removes a tag they had added by hand, and a rule gives that tag: `apply` would
   add it back.

## Decision
This extends ADR 0016; it doesn't replace it.
- Deleting a rule, directly or by the account/card cascade, converts its live RULE
  assignments to MANUAL (`rule_id` cleared), in the same transaction. Rules never touch them
  again. Disabling a rule converts nothing: `apply` removes its tags as before.
- Every tag the user removes by hand (`PUT …/tags`), MANUAL or RULE, is dismissed: rules never
  add it back to that item. Adding it again by hand clears the dismissal. Deleting a tag or
  an item doesn't dismiss anything.

## Alternatives considered
- Leaving the tags and letting `apply` remove them: the history of a deleted rule's work, and
  the money in receivables, disappears on an unrelated `apply`.
- Deleting the tags together with the rule: the same loss, only sooner.
- Dismissing only removed rule tags (ADR 0016 as written): a tag the user deliberately removed
  could come back.

## Consequences
- `ITagAssignmentRepository` gains `DetachRules(ruleIDs)`, and the rule repository's
  account/card cascade returns the IDs of the rules it deleted.
- "Disable" and "delete" now differ for a rule's past tags; the API docs must say so.

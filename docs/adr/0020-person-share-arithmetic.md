# 0020. Person shares: exact sum, manual overflow refused, rule overflow skipped

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
ADR 0016 says a person tag on an expense can carry a share (a percentage or a fixed amount),
none means the whole amount, and shares can't exceed the amount in total. Three details are
not settled:
1. Percentages rounded to cents one by one can add up to more than the amount (two 50% shares
   of R$ 0.05 are 3 + 3 cents), so a valid split would be refused.
2. Rules run without the user (on create, on import, on apply). A rule can give a person tag
   whose share, added to the item's other person shares, goes above 100%. Failing the create
   or the import because of a rule would block the user for something they didn't type.
3. Tag rules can give shares only on person tags. Turning a person tag into a normal tag
   would leave shares on a non-person tag.

## Decision
- **Exact check.** The person shares of an item are valid when
  `Σ fixedCents × 10000 + Σ bps × amountCents ≤ amountCents × 10000`, where a person tag
  without a share counts 10000 bps. No per-share rounding is involved. (`ShareOf`, which rounds
  to the nearest cent, is only for showing or summing money, e.g. in 4b.)
- Consequently two person tags without a share on one expense are refused (200%).
- **Manual tags** (`PUT …/tags`, confirm with explicit tags): an overflow is a 422 and nothing
  is saved.
- **Rule tags** (`service.ReconcileRuleTags`): manual person shares are counted first, then
  the wanted rule tags in rule order (priority, then age); a person tag that would push the
  total above 100% is **skipped** — not saved, not an error. A later `apply` adds it if room
  appears. Non-person tags are never skipped.
- **Shares on incomes** are dropped from rule actions and refused on manual tags.
- **Person → normal** (`PATCH /tags/:id {isPerson:false}`) is a 409 while any live assignment
  **or rule action** of the tag has a share.
- For a recurring series the amount is the latest segment's.

## Alternatives considered
- Rounded per-share sum (as written in the WIP): refuses valid splits on small amounts.
- Failing the create/import when a rule overflows: a rule would block the user's own action.
- Scaling all shares down to fit: changes numbers the user typed; receivables (4b) would be
  wrong without warning.

## Consequences
- The same arithmetic must be used in `ValidateAssignments` and `ReconcileRuleTags` (one
  helper in `domain/service`).
- A skipped rule tag is invisible to the user except through its absence; the apply response
  counts only what changed.
- 4b receivables can trust that, at the time of tagging, an item's person shares never exceed
  its amount (but see the open question about lowering a series' amount later).

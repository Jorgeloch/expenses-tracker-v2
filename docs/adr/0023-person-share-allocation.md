# 0023. Person shares allocated per installment and occurrence; repayments split equally

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
ADR 0020 fixes how person shares are validated (exact arithmetic) and leaves `ShareOf`
(nearest cent, half up) for showing and summing money. Receivables (ADR 0022) must turn a
share on a whole item into an amount per installment or per occurrence, and they must not
create or lose cents:
- a 50% share of R$ 100.00 in 3 installments rounded per installment is 16.67 + 16.67 +
  16.67 = 50.01;
- a fixed share (R$ 40.00) on a 3-installment purchase must say which installment carries
  how much;
- a fixed share on a recurring expense was validated against the latest segment's amount
  only; an override or an older segment can make an occurrence smaller than the share;
- incomes carry no shares (ADR 0020), so an income tagged with two persons has no rule for
  who repaid what.

## Decision
As answered by the user (Q3–Q6 of the plan):
- **Expenses (whole first, then split).** A person's part of an expense is computed once on
  its total: `ShareOf(share, total)` (nil = the total, percent rounded half up once, fixed =
  the amount). That part is then split over the installments with `Money.Split(N)`, exactly
  as the installments themselves (leftover cents on the first ones). A cash expense is one
  part. `service.ShareParts(share, total, n)` does both steps. With no share the parts equal
  the installments.
- **Recurring occurrences (per occurrence).** Each occurrence, after its override, owes
  `ShareOf(share, occurrenceAmount)` for a percent, and `min(fixed, occurrenceAmount)` for a
  fixed share. Skipped occurrences owe nothing.
- **Refunds** tagged with a person count negatively, with the same allocation.
- **Repayments.** An income tagged with several person tags is split equally among them with
  `Money.Split(n)`, the tags ordered by ID (creation order), so the sum of `repaid` over every
  person equals the money received.
- No rounding anywhere else: sums of lines are exact sums of cents.

## Alternatives considered
- Percent per installment (`ShareOf` on each one): cents drift from the share of the total.
- Fixed share entirely on the first installment: front-loads the debt; differs from how the
  card bills it.
- Fixed share prorated by installment amount: the same result as `Split` for equal
  installments, with more arithmetic.
- An income with two persons counting fully for each: `repaid` would add up to more money
  than was received.
- Refusing a second person tag on incomes: changes tagging rules (ADR 0016/0020) and their
  tests for a reporting concern.

## Consequences
- The per-installment amounts of a share always add up to the share of the total.
- `min(fixed, occurrence)` means a lowered occurrence lowers what the person owes for it,
  which the user sees in the detail lines (`itemAmount` vs `amount`).
- With several fixed shares on a recurring expense and a lowered occurrence, each share is
  capped on its own, so their sum can exceed that occurrence; accepted as a rare edge.

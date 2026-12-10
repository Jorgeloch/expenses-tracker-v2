# 0036. The front mirrors the invoice-competence rule, for explanation only

- **Status:** Accepted
- **Date:** 2026-12-10

## Context
Which bill a credit purchase goes to depends on the account's closing and due days (ADR
0009). The rule has three parts:
- a purchase on or after the closing day goes to the next bill;
- the closing day is clamped in short months;
- a due day on or before the closing day means the bill is due in the month after it closes.

Users mix up the closing day and the due day, and a wrong value silently puts every future
purchase on the wrong bill in the projection. A worked example while the days are being typed
("a purchase made today goes to the bill that closes on 25/12 and is due on 05/01/2027") is the
clearest explanation. The alternative is a round trip to core on every keystroke, and core has
no endpoint for that.

## Decision
- `features/accounts/domain/services/bill-schedule.ts` ports
  `entity.BankAccount.InvoiceCompetence` line by line and adds the closing and due dates of
  that bill (`billFor`).
- It is used **only to explain**: the account form's live example and the account detail
  summary. Nothing computed by it is ever sent to core or used for amounts. Wherever core
  returns a competence (expenses, installments, the projection), the front shows core's value.
- Its test copies core's `InvoiceCompetence` test table case for case, with a comment naming
  the source file. Changing the rule in core means changing both tables in the same change;
  the SE review checks it.

## Alternatives considered
- **Help text only:** no drift risk, but it is abstract exactly where users make mistakes.
- **A core endpoint (`GET /bank-accounts/bill-preview?closingDay&dueDay&date`):** one source of
  truth, but it adds a request per keystroke and a new contract, for a display-only hint.
- **Computing competences in the front for other screens:** rejected. Core stays the only
  source of numbers (ADR 0015).

## Consequences
- Two implementations of a small rule must stay in step; the copied test table is the guard.
- If the rule ever grows (e.g. business days or holidays), this ADR is revisited and the
  example moves to a core endpoint.

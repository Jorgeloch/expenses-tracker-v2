# 0009. Bills by due month; installments on consecutive bills

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
Credit-card purchases are paid on bills; which bill depends on the account's closing and due
days, which belong to each user's account, not to the bank.

## Decision
`BankAccount` holds the closing and due days. A bill's "competence" is its **due month**; a
purchase on or after the closing day goes to the next bill (`InvoiceCompetence`). A credit
expense is split into installments with consecutive competences from its first bill. A credit
expense needs a bank account; the card is optional (some invoice rows have no card). Banks are
reference data seeded by migrations.

## Alternatives considered
- Competence by purchase month — doesn't match when money actually leaves.

## Consequences
The projection counts credit spending on its bill (0015); reconciliation matches by
competence (0011).

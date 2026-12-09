# 0007. Money as signed int64 cents

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
Amounts must be exact, and balances can go negative.

## Decision
`valueobject.Money` is a signed int64 of cents. `ParseMoney("98.16")` never goes through
floats; `Split(n)` spreads leftover cents over the first parts. In JSON, money is a decimal
string; in the database, `BIGINT` cents. Refunds are stored positive and count negatively.

## Alternatives considered
- float64 — rounding errors.
- A decimal library — unnecessary for a single currency with 2 decimals.

## Consequences
Clients (the front-end included) must keep money as decimal strings, never floats.

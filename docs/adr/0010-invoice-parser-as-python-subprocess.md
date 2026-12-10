# 0010. Invoice parser as a Python subprocess with a CSV contract

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
Statement PDFs are bank-specific; the parser already exists in Python (`scripts/faturas`,
pypdf) and evolves per bank layout.

## Decision
Core runs `FATURAS_CMD -m src.main <pdf> -o <csv>` in `FATURAS_DIR` behind the
`InvoiceParser` port, with a timeout and its own process group. The contract is the CSV
`bank,date,value,description,card,installments,type` (`value` always positive, `type` is
`compra`/`estorno`/`encargo`, previous-bill payments left out).

## Alternatives considered
- Rewriting the parser in Go — loses the Python PDF tooling and the existing work.
- A separate parser service — more infrastructure for one caller.

## Consequences
The CSV columns are a contract: changing them needs both sides. Adding a bank means a new
`Interpretador` in Python and a seed migration in core.

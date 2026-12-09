# 0014. Paginate every listing

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
Listings grow without bound (expenses over years); the API should be future-proof before the
front-end consumes it.

## Decision
Every listing takes `?page=&pageSize=` (defaults 1 and 20, max 100) and returns
`data: {items, page, pageSize, totalItems, totalPages}`. Stored data is paged in SQL
(`repository.Page` / `Paged[T]`, stable ordering); lists computed in memory (occurrences,
series) are sorted and then sliced. Internal callers that compute over a whole listing
(projection, reconciliation) use `repository.All`, so paging can't truncate a calculation. The
projection keeps its own month window (0015).

## Alternatives considered
- Cursor pagination — harder for page-numbered UIs; not needed at this scale.

## Consequences
New listings must embed `PageRequestDTO` and return `PageDTO[T]`. Docs use the non-generic
`shared.Page` mirror (kept in sync by a test).

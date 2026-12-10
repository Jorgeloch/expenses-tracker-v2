# Architecture Decision Records

Every architectural decision of the project, one file per decision. The `software-engineer`
agent reads this index before designing and adds a **Proposed** ADR for each new decision in
a plan; it becomes **Accepted** when the user approves the plan. A changed decision gets a new
ADR that supersedes the old one — ADRs are never rewritten (see
`.claude/AGENT_DIRECTIVES.md`, directive 11).

## Index

| # | Title | Status |
|---|---|---|
| [0001](0001-record-architecture-decisions.md) | Record architecture decisions as ADRs | Accepted |
| [0002](0002-monorepo-with-independent-parts.md) | Monorepo with independent parts | Accepted |
| [0003](0003-core-clean-architecture-layering.md) | Core layered with DDD and clean architecture | Accepted |
| [0004](0004-postgres-gorm-goose-migrations.md) | PostgreSQL with GORM as a mapper and goose SQL migrations | Accepted |
| [0005](0005-audit-columns-and-soft-delete.md) | Audit columns and soft delete on every table | Accepted (LGPD part amended by 0024) |
| [0006](0006-jwt-argon2id-auth-and-user-scoping.md) | JWT + Argon2id auth, user-scoped data, 404 for others' data | Accepted |
| [0007](0007-money-as-int64-cents.md) | Money as signed int64 cents | Accepted |
| [0008](0008-recurrence-rules-not-occurrences.md) | Store recurrence rules, never occurrences | Accepted |
| [0009](0009-invoice-competence-and-installments.md) | Bills by due month; installments on consecutive bills | Accepted |
| [0010](0010-invoice-parser-as-python-subprocess.md) | Invoice parser as a Python subprocess with a CSV contract | Accepted |
| [0011](0011-async-invoice-import.md) | Asynchronous invoice import with preview and confirm | Accepted |
| [0012](0012-versioned-api-contract-with-swag.md) | Versioned HTTP API with its contract in docs/vN | Accepted |
| [0013](0013-response-envelope.md) | One response envelope for success and errors | Accepted |
| [0014](0014-paginate-every-listing.md) | Paginate every listing | Accepted |
| [0015](0015-projection-computed-on-read.md) | Monthly projection computed on read | Accepted |
| [0016](0016-tags-and-tag-rules.md) | Tags per item/series, person shares and tag rules | Accepted |
| [0017](0017-nextjs-heroui-mvvm-front-end.md) | Front-end in Next.js + HeroUI with MVVM | Accepted |
| [0018](0018-agent-based-development-loop.md) | Development through four agents in a review/test loop | Accepted |
| [0019](0019-shared-tagging-service.md) | Shared tagging service in application/tagging, per-module tag use cases | Accepted |
| [0020](0020-person-share-arithmetic.md) | Person shares: exact sum, manual overflow refused, rule overflow skipped | Accepted |
| [0021](0021-rule-deletion-and-dismissals.md) | Deleted rules leave MANUAL tags; every tag removed by hand is dismissed | Accepted |
| [0022](0022-receivables-computed-on-read.md) | Receivables and tag totals computed on read, over a shared history loader | Accepted |
| [0023](0023-person-share-allocation.md) | Person shares allocated per installment and occurrence; repayments split equally | Accepted |
| [0024](0024-account-erasure-scrub-soft-delete-and-purge.md) | Account erasure: scrub and soft-delete everything the user owns; purge later | Accepted |
| [0025](0025-reject-tokens-of-deleted-accounts.md) | Reject the tokens of deleted accounts on every authenticated route | Accepted |
| [0026](0026-front-bff-session-cookie-and-core-proxy.md) | The Next.js server is a BFF: httpOnly session cookies, transparent refresh and a same-origin proxy to core | Accepted |
| [0027](0027-front-api-types-generated-from-openapi.md) | Front API types generated from core's OpenAPI doc; responses parsed with zod at the boundary | Accepted |
| [0028](0028-front-pt-br-ui-and-locale-safe-formatting.md) | Front UI in pt-BR through next-intl; money and dates without floats or time-zone shifts | Accepted |
| [0029](0029-front-e2e-against-real-core.md) | Front E2E tests run against a real core and Postgres in their own database | Accepted |
| [0030](0030-front-mobile-first-and-wcag-aa.md) | Front is mobile first and meets WCAG 2.2 AA, checked by automated tests | Accepted |
| [0031](0031-short-access-tokens-and-rotating-refresh-tokens.md) | Short-lived access tokens and rotating, revocable refresh tokens (extends 0006) | Accepted |
| [0032](0032-web-security-no-cors-csrf-defense-and-security-headers.md) | Web security: no CORS in core, layered CSRF defense in the BFF, security headers and CSP | Accepted |
| [0033](0033-front-forms-react-hook-form-and-zod.md) | Front forms with react-hook-form and zod schemas, owned by the ViewModel | Accepted |
| [0034](0034-in-memory-rate-limiting-of-auth-routes.md) | In-memory rate limiting of the auth routes, per IP and per email | Accepted |
| [0035](0035-front-paged-lists-and-mutation-policy.md) | Front lists keep the page in the URL; mutations wait for core and invalidate (no optimistic updates) | Accepted |
| [0036](0036-front-mirrors-invoice-competence-for-explanation.md) | The front mirrors the invoice-competence rule, for explanation only | Accepted |

## Template

```markdown
# NNNN. <Title>

- **Status:** Proposed | Accepted | Superseded by [NNNN](NNNN-title.md)
- **Date:** YYYY-MM-DD

## Context
What forces the decision: the problem, the constraints.

## Decision
What we do, stated plainly.

## Alternatives considered
Each option and why it lost.

## Consequences
What gets easier, what gets harder, what must now be kept true.
```

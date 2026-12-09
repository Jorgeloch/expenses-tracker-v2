# Plan: Phase 4b, receivables ("who owes me") and tag totals (core)

Branch `feature/receivables`, from the committed tags phase (4a, [plan](tags.md)). Back-end
only (`core/`); the front (ADR 0017) is out of scope. Status: **approved by the user
(2026-12-09)** with every question of section 2.2 answered; ADRs
[0022](../adr/0022-receivables-computed-on-read.md) and
[0023](../adr/0023-person-share-allocation.md) are Accepted. Nothing is held back.

## 1. Context

The user pays things for other people on their own cards (a purchase in installments, a
shared subscription) and gets paid back later. Phase 4a stores who: **person** tags on
expenses and recurring expense series, each with an optional **share** (percent or fixed
amount, none = 100%), and tags on income series. 4b reads them:

- **Who owes me** — per person tag: **due** (their part of what was already charged),
  **upcoming** (their part of future installments/occurrences), **repaid** (incomes tagged
  with them), **balance** = due − repaid (negative = they paid ahead), plus the lines behind
  the numbers.
- **Tag totals** — expense and income totals per tag over a month range (tags overlap, so the
  totals don't add up to the projection).
- **The projection doesn't change**: an expense paid for someone still leaves the account;
  the repayment is an income.

Intended outcome: three new GET routes with the envelope and pagination, the numbers agree
with the projection item by item, the OpenAPI doc is regenerated, every unit has tests, and
the acceptance example (section 4.4) and the smoke test (section 8) pass.

## 2. Decisions

### 2.1 Decided in this plan
| # | Decision | Where |
|---|---|---|
| D1 | Computed on read, never stored; built from `service.ProjectionItems`, so every installment, occurrence and income has the same month, amount, override and refund flag as in the projection. No migration. | ADR 0022 |
| D2 | The projection's loader moves to a shared non-module package `application/history` (`Loader.Load` → `service.ProjectionData`) with `MaxMonthsAhead`; `projection` keeps its fields and its exported `MaxMonthsAhead` (= `history.MaxMonthsAhead`); its tests must pass **untouched**. | ADR 0022 |
| D3 | New port method `ITagAssignmentRepository.ListByTags(ctx, userID, tagIDs)` (live assignments of the tags, every kind). Uses the existing `tag_assignments_tag_idx`. | ADR 0022 |
| D4 | Only **person** tags have receivables. `GET /receivables/:tagId` for a malformed, unknown, another user's or **non-person** tag is a **404**. | this plan |
| D5 | `GET /receivables` lists **every** person tag (zeros included), by name, paged in SQL (`ITagRepository.ListByUser{IsPerson: true}`); only the page's tags are summarized. | this plan |
| D6 | Detail lines carry both the item's full amount (`itemAmount`) and the person's part (`amount`), the share used, and a `status` (`DUE`/`UPCOMING` for owed lines, `RECEIVED`/`EXPECTED` for repayments). | this plan |
| D7 | Month filters are `YYYY-MM` and apply to the line's month (`Competence`: the bill month for bill items, the date's month otherwise), as in the projection. | this plan |
| D8 | Tag totals use the items' **full** amounts (a person tag's total is what was spent with that tag, not the person's share; shares are the receivables' job). Refunds subtract. Every tag of the user is listed (zeros included), by name, paged in SQL. | this plan (see Q9) |
| D9 | The tag report's `to` after the horizon (current month + 11) is a **422** (not silently lowered as in the projection, because a page DTO has no room to echo the effective range). No span cap: nothing iterates months. | this plan |
| D10 | Lines of a recurring series point at the segment (`sourceId`, same as the projection) and at the series (`seriesId`), so the client can open either. | this plan |

### 2.2 Questions — resolved (user, 2026-12-09)
The user chose the recommended answer on every question, and the contract below already
follows them:
- **Q1 → (a).** Billed items are due when bill month ≤ current month; other items when
  date ≤ today.
- **Q2 → recommended.** All remaining installments; recurring occurrences and recurring
  incomes up to current month + 11.
- **Q3 → recommended.** The share of the whole purchase, then split like the installments.
- **Q4 → recommended.** Applied per occurrence after overrides: a percent is rounded per
  occurrence, a fixed amount is capped at the occurrence, and a skipped occurrence owes nothing.
- **Q5 → recommended.** Tagged refunds reduce what is owed; untagged ones don't count.
- **Q6 → recommended.** Split equally among the person tags, with the leftover cents going
  by tag creation order (ID).
- **Q7 → recommended.** Future repayments are not in `repaid`; they are `EXPECTED` lines.
  **SE decision on the optional total: not added.** The summary stays `{tagId, name,
  color?, due, upcoming, repaid, balance}`, as the user's original contract has it.
  `?status=EXPECTED` on the detail route lists them. An `expected` field can be added later
  without breaking clients.
- **Q8 → newest first**, with the `from`/`to`/`status` filters.
- **Q9 → included.** D8 (full amounts, every tag listed) and D9 (`to` past the horizon →
  422) stand.

The analysis behind each question is kept below for the record.

- **Q1 — "today" boundary for due vs upcoming.**
  (a) **Recommended:** items on a bill (installments, occurrences charged to an account) are
  due when their **bill month ≤ the current month**; items without a bill (cash expenses,
  occurrences not on an account) when their **date ≤ today**. Matches the original
  "competence or date up to today".
  (b) everything by month (a cash expense dated the 25th is already due on the 9th);
  (c) bills by their due **date** (account due day): on Dec 9 with due day 15, December's
  bill is still upcoming. More precise, but the acceptance example would show 0 due.
- **Q2 — how far "upcoming" goes.** **Recommended:** every remaining installment (finite,
  real debt, up to 72 months), but recurring occurrences only up to the projection horizon
  (current month + 11), since open-ended series never end. Alternatives: no upcoming for
  recurring expenses at all; or up to the series' end with the horizon only for open ones.
- **Q3 — percent/fixed share over installments.** **Recommended:** compute the person's part
  of the **whole** expense once (percent rounded half up once; fixed = the amount), then
  split it over the installments like the installments themselves (`Money.Split`, leftover
  cents first). 50% of R$ 100.00 in 3× = 16.67 + 16.67 + 16.66 (= 50.00). A fixed R$ 40.00
  on 3× = 13.34 + 13.33 + 13.33. Alternatives: percent per installment (drifts: 50.01);
  fixed amount all on the first installment.
- **Q4 — shares on recurring occurrences.** **Recommended:** per occurrence after its
  override: percent → rounded half up per occurrence; fixed → the fixed amount, **capped at
  the occurrence's amount** when an override or an older segment made it smaller. Skipped
  occurrences owe nothing.
- **Q5 — refunds.** **Recommended:** a refund tagged with the person **reduces** what they
  owe (negative line, same allocation). It must be tagged with them — a refund of their
  purchase that isn't tagged doesn't count (rules on the same description usually tag it).
- **Q6 — an income tagged with two persons.** Incomes can't carry shares (ADR 0020).
  **Recommended:** split it **equally** between them (`Money.Split`, by tag creation order),
  so the total repaid equals the money received. Alternatives: counts fully for each
  (double counts); refuse a second person tag on incomes (changes 4a rules and tests).
- **Q7 — future repayments** (an income dated after today, or a recurring income from the
  person). **Recommended:** not in `repaid` (only money already received counts); listed as
  `EXPECTED` lines up to the horizon. Alternative: add an `expected` total to the summary
  (additive, cheap). (Resolved: not added.)
- **Q8 — detail lines: order and filters.** **Recommended:** newest first (month, then date,
  descending — like the expense listing), with optional `from`/`to` (months) and `status`
  filters, paginated. Alternative: oldest first, like a statement.
- **Q9 — the tag report in this phase.** **Recommended: include it** (one use case, one
  domain function, same loader). Confirm D8 (full amounts, not shares) and D9.

Not reopened: the LGPD gap of 4a (person tag names are not anonymized by `DELETE /me`) stays
out of scope; receivables add no new stored personal data.

## 3. Review of the existing code (what 4b reuses)

- `service.ProjectionItems(data, until)` already expands installments (by bill),
  occurrences (overrides applied, skipped left out, account bills), incomes, and the refund
  sign; items carry `SourceID` (expense, income or **segment** ID), `Installment` (only when
  `Total > 1`), `BankAccountID` (set ⇔ the item is on a bill). It drops items after `until`.
- `application/projection/load_projection_data.go` — the loader to extract (D2). Its
  `items` keeps working as `service.ProjectionItems(history.Load(...), until)`.
- `valueobject.ShareOf` (half up) and `Money.Split` (leftover cents first) are the only
  rounding primitives needed.
- `ITagRepository.ListByUser(filter{IsPerson}, page)` pages the tags; `FindByID` serves the
  404s; `application.ParseResourceID`, `ParsePage`, `MapPage`, `SlicePage` exist.
- Missing: a way to list assignments by tag (D3). `ListByItems` needs item IDs.

## 4. Domain and API contract

### 4.1 Domain (`internal/domain`)
- `valueobject/receivable_status.go`: `ReceivableStatus` = `DUE` | `UPCOMING` | `RECEIVED` |
  `EXPECTED`; `ParseReceivableStatus(s)` (exact values; anything else is a 422; the caller
  treats `""` as no filter).
- `service/share_parts.go`: `ShareParts(share *valueobject.Share, total valueobject.Money, n int) ([]valueobject.Money, error)`
  — `ShareOf(share, total).Split(n)` (ADR 0023). `n < 1` → validation error.
- `service/receivables.go`:
  - `ReceivableInput{Data ProjectionData; Assignments []entity.TagAssignment; Today time.Time; Horizon valueobject.YearMonth}`
    — `Assignments` are the live assignments of **person** tags only (the caller filters).
  - `ReceivableLine{TagID; Item ProjectionItem; SeriesID *valueobject.ID; Share *valueobject.Share; Amount valueobject.Money; Status valueobject.ReceivableStatus}`
    — `Item` is the projection item (full amount, signed for the balance); `Amount` is the
    person's part: positive for owed lines, **negative for refunds**, positive for
    repayments.
  - `ReceivableLines(in) []ReceivableLine`, ordered by competence, date, kind, source ID
    (chronological; the application reverses):
    1. `until` = max(`Horizon`, the last installment competence in `Data`); items =
       `ProjectionItems(Data, until)`; drop occurrences and incomes after `Horizon` (Q2).
    2. Expense items (cash / installment): assignments of kind `EXPENSE` with
       `ItemID = SourceID`; part = `ShareParts(share, expense.Amount, len(installments))[k-1]`
       (cash: k = 1; `Installment == nil` → k = 1); refunds negated (Q3, Q5).
    3. Recurring expense items: assignments of kind `RECURRING_EXPENSE` on the segment's
       `SeriesID`; part = percent → `ShareOf(share, occ)`; fixed → `min(fixed, occ)`; nil →
       occ (Q4).
    4. Income items: assignments of kind `INCOME` on the income's `SeriesID`; the amount is
       split equally among the person tags on it, ordered by tag ID (Q6).
    5. Status: owed line with `Item.BankAccountID != nil` → `DUE` iff
       `Competence ≤ month(Today)`; otherwise `DUE` iff `Date ≤ Today`; else `UPCOMING`.
       Repayment → `RECEIVED` iff `Date ≤ Today`, else `EXPECTED` (Q1, Q7).
  - `ReceivableSummary{TagID; Due, Upcoming, Repaid, Balance valueobject.Money}` and
    `SummarizeReceivables(lines, tagIDs []valueobject.ID) []ReceivableSummary` — one per
    given tag, in that order, zeros when it has no line; `Due` = Σ DUE, `Upcoming` =
    Σ UPCOMING, `Repaid` = Σ RECEIVED, `Balance = Due − Repaid`. `EXPECTED` isn't summed.
- `service/tag_totals.go`: `TagTotal{TagID; Expenses, Incomes valueobject.Money}` and
  `TagTotals(data ProjectionData, assignments []entity.TagAssignment, from, to valueobject.YearMonth) map[valueobject.ID]TagTotal`
  — items = `ProjectionItems(data, to)` with `Competence ≥ from`; each item adds its full
  amount to every tag on it (expense side: `−Item.Amount`, so refunds subtract; income
  side: `Item.Amount`). Shares are ignored (D8).
- `repository/tag_assignment.go`: `ListByTags(ctx, userID, tagIDs []valueobject.ID) ([]entity.TagAssignment, error)`
  — live assignments of those tags, every kind, user-scoped; empty `tagIDs` → nil.

### 4.2 Application (`internal/application`)
**`history/`** (new shared package, no use cases, no HTTP surface): `doc.go`,
`loader.go` — `const MaxMonthsAhead = 11`; `Loader{Accounts, Expenses, Incomes, RecurringExpenses, Overrides}`
with `Load(ctx, userID, until valueobject.YearMonth) (service.ProjectionData, error)` — the
body of today's `loader.items` minus the final `ProjectionItems` call.
**`projection/`**: `load_projection_data.go` keeps `loader.items` (same signature) built on
`history.Loader`; `MaxMonthsAhead = history.MaxMonthsAhead`. No other change.

**`receivable/`** — `doc.go`, `receivable_mapper.go`, `receivable_data.go` (module helper:
given the user and a set of person tags, `History.Load(current+11)`, `Assignments.ListByTags`,
`service.ReceivableLines`), and:
| File | Use case | Fields | Notes |
|---|---|---|---|
| `list_receivables.go` | `ListReceivables` | `Tags`, `Assignments`, `History history.Loader`, `Clock` | `ListByUser{IsPerson:true}` paged; summaries of the page's tags; `MapPage` |
| `list_receivable_lines.go` | `ListReceivableLines` | same | `ParseResourceID`; `FindByID` (404), non-person → 404 (D4); filters; newest first; `SlicePage` |

DTOs in `receivable/dto/`:
- `list_receivables_request_dto.go` — `ListReceivablesRequestDTO{appdto.PageRequestDTO}`.
- `receivable_dto.go` — `ReceivableDTO{tagId, name, color?, due, upcoming, repaid, balance}` `@name Receivable` (money as decimal strings).
- `list_receivable_lines_request_dto.go` — `ListReceivableLinesRequestDTO{TagID "-"; From, To, Status form; appdto.PageRequestDTO}`.
- `receivable_line_dto.go` — `ReceivableLineDTO` `@name ReceivableLine`:
  `kind` (`CASH_EXPENSE|INSTALLMENT|RECURRING_EXPENSE|INCOME|RECURRING_INCOME`, the
  projection's kinds), `status` (`DUE|UPCOMING|RECEIVED|EXPECTED`), `date`, `month`
  (`YYYY-MM`), `description`, `itemAmount` (the installment/occurrence/income amount,
  positive), `amount` (the person's part, signed as in 4.1), `share` (`appdto.ShareDTO`,
  omitted = whole amount or a repayment), `sourceId`, `seriesId?`, `installment?` (`"1/3"`),
  `overridden`, `refund`.

**`report/`** — `doc.go`, `report_mapper.go`, `get_tag_report.go` (`GetTagReport`: `Tags`,
`Assignments`, `History`, `Clock`). Parses `from`/`to` (`YYYY-MM`, default the current month
each; `to < from` 422; `to` after current+11 422), pages **all** tags by name in SQL, loads
the page's assignments with `ListByTags`, `History.Load(to)`, `service.TagTotals`.
DTOs in `report/dto/`: `get_tag_report_request_dto.go` (`{From, To form; PageRequestDTO}`),
`tag_total_dto.go` (`TagTotalDTO{tagId, name, color?, isPerson, expenses, incomes}` `@name TagTotal`).

Modules don't import each other: tag fields are mapped from `entity.Tag` in each module's
mapper; shares through `tagging.ToShareDTO` (shared package, allowed).

### 4.3 HTTP (under `/api/v1`, bearer auth, envelope; every response below is a page)
| Method | Path | Query | Success | Errors |
|---|---|---|---|---|
| GET | `/receivables` | `page`, `pageSize` | 200 `Page<Receivable>` | 401, 422 page |
| GET | `/receivables/:tagId` | `from`, `to` (YYYY-MM), `status`, `page`, `pageSize` | 200 `Page<ReceivableLine>` | 401, 404 (malformed/unknown/other user's/non-person tag), 422 (bad month, `to < from`, bad status, page) |
| GET | `/reports/tags` | `from`, `to` (YYYY-MM), `page`, `pageSize` | 200 `Page<TagTotal>` | 401, 422 (bad month, `to < from`, `to` after the horizon, page) |

Presentation files: `docs/v1/receivable_controller.go` (`ReceivableController{List, Lines}`),
`docs/v1/report_controller.go` (`ReportController{Tags}`) with swag annotations
(`shared.Response{data=shared.Page{items=[]dto.ReceivableDTO}}`, …; the descriptions say:
balance = due − repaid; upcoming covers all installments but recurring occurrences only up to
current month + 11; tag totals overlap and use full amounts); `api/v1/receivable_controller.go`,
`api/v1/report_controller.go`; `routes.go` (`Deps` + 3 routes); `build_deps.go` (one
`history.Loader{…}` built once and given to the three new use cases as `History`; the
projection use cases keep their repository fields unchanged).
`doc.go`'s `--dir` already covers `application/`; no change.

### 4.4 Acceptance example (fixed clock 2026-12-09)
Account closing on the 8th, due on the 15th; person tag Luiza; a credit purchase of
R$ 710.52 in 3× on 2026-11-20 (bills Dec, Jan, Feb) tagged Luiza with no share:
`GET /receivables` → Luiza `due 236.84`, `upcoming 473.68`, `repaid 0.00`, `balance 236.84`.
An income of R$ 236.84 on 2026-12-09 tagged Luiza → `repaid 236.84`, `balance 0.00`, and
`GET /projection` (December) income is 236.84 higher than before; expenses unchanged.

## 5. Work split

Back-end developer only (`core/`). The front-end developer has nothing in 4b.
Order and independence inside the back-end:
1. Step 1 (domain) and step 2 (`ListByTags` persistence + fake) are independent.
2. Step 3 (`history` extraction) is independent of 1–2 and must leave the projection tests
   green untouched.
3. Steps 4 (`receivable`) and 5 (`report`) need 1–3 and are independent of each other.
4. Step 6 (presentation) needs 4–5. Step 7 (docs) last.
Q1–Q9 are resolved, so nothing is blocked.

## 6. Test plan (TDD), in build order

Tests mirror `internal/` under `core/tests/`, black-box (`<pkg>_test`), one test file per
source file. Each bullet is a case to write **first**. **No existing test may change**; if
one breaks (the projection ones especially), stop and report it.

### Step 1 — domain (`tests/internal/domain/…`)
- `valueobject/receivable_status_test.go`: the four values parse; `"due"`, `"X"`, `""`
  → 422.
- `service/share_parts_test.go`: nil share = `Split` of the total (710.52/3 → 236.84 ×3);
  50% of 100.00 in 3 → 16.67, 16.67, 16.66 (sum 50.00); 33.33% of 0.05 in 1 → 0.02 (half
  up: 1.6665 → 2 cents); fixed 40.00 in 3 → 13.34, 13.33, 13.33; fixed in 1 → itself;
  `n = 0` → validation error; parts always sum to `ShareOf(share, total)` (table over a few
  amounts/bps).
- `service/receivables_test.go` (fixtures built with entities, `Today` 2026-12-09):
  - acceptance: 710.52 3× on bills Dec/Jan/Feb, no share → DUE 236.84 (1/3), UPCOMING
    236.84 ×2; summary due 236.84, upcoming 473.68.
  - bill boundary (Q1a): installment on the current bill is DUE even though its due date
    is the 15th; installment on next month's bill is UPCOMING; a cash expense dated
    2026-12-10 is UPCOMING, dated 2026-12-09 is DUE.
  - recurring on an account (closing day 8): occurrence dated 2026-12-08 (on the closing
    day, so its bill is Jan 2027) → UPCOMING; recurring not on an account: 2026-12-05 → DUE.
    (Corrected in review 1: a 2026-12-05 occurrence with closing day 8 is on December's bill.)
  - horizon (Q2): a 24× purchase lists all 24 installments; an open-ended monthly recurring
    expense stops at 2027-11 (current + 11); a recurring income likewise.
  - shares on installments (Q3): 50% and fixed 40.00 on 3× as in `share_parts_test`.
  - recurring shares (Q4): percent per occurrence (33.33% of 39.90 → 13.30); override to
    50.00 → percent of 50.00; fixed 30.00 with an override to 20.00 → 20.00; a skipped
    occurrence has no line; an older segment with a lower amount caps the fixed share.
  - refund (Q5): a tagged refund of 100.00 → line −100.00 and due lowered; an untagged one
    changes nothing.
  - repayments (Q6, Q7): income tagged with one person → RECEIVED full amount; with two →
    split 0.01-exact (100.01 → 50.01 / 50.00 by tag ID order); an income dated tomorrow →
    EXPECTED, not in `Repaid`; a recurring income tagged → one line per occurrence ≤
    horizon.
  - series: assignments on `SeriesID` cover every segment (a split series keeps its lines);
    `SeriesID` set on recurring lines, nil on expenses.
  - non-tagged items and other tags' assignments produce no lines; two person tags with 50%
    each on one expense → two lines summing to the item.
  - `SummarizeReceivables`: zeros for a tag with no line; order of the given tags; negative
    balance when repaid > due; `EXPECTED` and `UPCOMING` not in balance.
  - order: chronological (competence, date, kind, source ID), stable across calls.
- `service/tag_totals_test.go`: an expense tagged A and B counts in both; installments only
  in their bill month inside `[from, to]`; occurrences with overrides, skipped left out;
  refunds subtract; incomes in `Incomes`; shares ignored (a 50% person share still counts
  the full amount); range excludes outside months; a tag with nothing → absent from the map.
- Existing `projection_items_test.go`, `projection_test.go`: green, untouched.

### Step 2 — persistence and fake
- `tests/internal/infrastructure/persistence/tag_assignment_repository_test.go` (**add**
  cases only): `ListByTags` returns the live assignments of the given tags across the three
  kinds with their shares; leaves out soft-deleted/dismissed ones, other tags, and another
  user's (same tag ID asked by another user → empty); empty `tagIDs` → empty, no query
  error.
- `tests/internal/testsupport/tags.go`: `ListByTags` on `InMemoryTagAssignments`, user- and
  soft-delete-scoped like the real one; `tests/internal/testsupport/tags_test.go` (add): the
  same three cases.
- Add `NewHistory(r *Repositories) history.Loader` next to `NewTagger`.

### Step 3 — `application/history` (`tests/internal/application/history/loader_test.go`)
- Loads accounts, expenses with installments, incomes, recurring segments and the overrides
  of recurring parents only, up to the end of `until`; leaves out expenses dated after it;
  user-scoped (another user's data absent); no data → empty `ProjectionData`, no error.
- The whole `tests/internal/application/projection/` and the projection controller tests
  pass **untouched** (the regression guard of the extraction).

### Step 4 — `application/receivable` (`tests/internal/application/receivable/…`, new `helpers_test.go`)
Fixtures through the real use cases (create account, expense, income, tags with
`PUT …/tags`), `FixedClock(2026, 12, 9)`.
- `list_receivables_test.go`: acceptance example end to end (due/upcoming/repaid/balance as
  strings); a person tag with nothing → zeros; normal tags not listed; by name, paged
  (`totalItems` = person tags); another user's tags and items never counted; 401 without
  actor; bad `pageSize` 422.
- `list_receivable_lines_test.go`: lines of the acceptance example newest first (3/3, 2/3,
  income, 1/3 by month/date); `status=DUE` keeps DUE only; `from`/`to` by month;
  `to < from` 422; bad month 422; bad status 422; paged; malformed ID 404; unknown 404;
  another user's tag 404; **non-person tag 404**; share and `itemAmount` vs `amount` on a
  50% line; `seriesId` on a recurring line.

### Step 5 — `application/report` (`tests/internal/application/report/…`)
- `get_tag_report_test.go`: default range is the current month; totals per tag with an
  overlapping expense in two tags; refunds subtract; incomes; every tag listed by name with
  zeros; paged; `to < from` 422; `to` after current + 11 → 422; bad month 422; another
  user's data excluded; 401.

### Step 6 — presentation (`tests/internal/presentation/…`)
- `docs/v1/receivable_controller.go`, `docs/v1/report_controller.go` + regenerate
  (`go generate ./internal/presentation/docs/...`); `doc_test.go`
  (`TestOpenAPIMatchesRoutes`) and `TestPageSchemaMatchesPageDTO` pass untouched.
- `api/v1/receivable_controller_test.go` (new): envelope and page fields on both routes;
  acceptance example over HTTP (create via the API, `PUT /expenses/:id/tags`,
  `POST /incomes` + `PUT /incomes/:id/tags`); 404 for another user's / non-person tag; 422
  bad status; 401 without token.
- `api/v1/report_controller_test.go` (new): envelope, page, 422 cases, 401.
- `api/v1/projection_controller_test.go` (**add** one case only): with the acceptance data,
  December `income` rises by the repayment and `expenses` are unchanged by tagging.

### Step 7 — docs
- `CLAUDE.md` (back-end developer, directive 6): a **Receivables** bullet under core
  architecture (history loader, ADR 0022/0023 rules, routes), `ListByTags` in the tags
  notes, `NewHistory` in the testsupport line, phase 4 marked done in the overview table.

## 7. Verification

From `core/`, Postgres up (`docker compose up -d postgres` from the root),
`TEST_DATABASE_URL` set:
```bash
gofmt -l . && go build ./... && go vet ./...
go generate ./internal/presentation/docs/... && git status --short internal/presentation/docs
go test -race -p 1 ./...
go test -coverpkg=./internal/... ./... | tail
git diff --stat -- tests/   # only additions to existing test files; list every one
```
The report lists pass/fail counts per package and confirms no existing test case changed
(additions to existing files are listed by name).

## 8. Smoke test (real server; synthetic data only, never statements)

Against `go run ./cmd/api` with a fresh user; `jq` prints statuses, counts and the totals of
this synthetic data only.
1. Register/login; create an account with closing day 1 and due day 10 (a purchase dated in
   the previous month lands on the current month's bill).
2. `POST /tags {"name":"Smoke Person","isPerson":true}` → 201; `POST /tags {"name":"Trip"}`.
3. `POST /expenses` credit 710.52 in 3× dated the first day of the previous month
   (`date -v-1m +%Y-%m-01`); `PUT /expenses/:id/tags` with both tags → 200.
4. `GET /receivables` → print `due`, `upcoming`, `balance` of the person: `236.84`,
   `473.68`, `236.84`; `totalItems` 1 (Trip isn't a person).
5. `GET /projection` → note the current month's `income`.
6. `POST /incomes` 236.84 dated today; `PUT /incomes/:id/tags` with the person → `balance`
   `0.00`; `GET /projection` income rose by 236.84, expenses unchanged.
7. `GET /receivables/<person>?status=UPCOMING` → `totalItems` 2;
   `?status=bad` → 422; `GET /receivables/<trip>` → 404.
8. `GET /reports/tags` → Trip `expenses` = the current month's installment (236.84); both
   tags listed; `?to=<current+12>` → 422.
9. (Review 1, R1) Create a second person tag; `POST /incomes` 100.01 dated today tagged with
   **both** persons → `GET /receivables?pageSize=1` (each page) and
   `GET /receivables/<each>?status=RECEIVED` show 50.01 and 50.00 (in creation order), never
   100.01 for either.

## 9. Review 1 fixes

SE review of the first implementation (2026-12-09). Owner of every item:
**backend-developer**. Test first; no existing test case may change (the new tests below are
additions).

### Rulings on the declared deviations
1. **Accepted, plan fixed.** The recurring example in step 1 was wrong (2026-12-05 with closing
   day 8 is on December's bill); the test's 2026-12-08 is right. Section 6 is corrected.
2. **Accepted.** Dropping standalone incomes after the horizon matches the loader, which never
   loads them anyway (`ListInRange` up to the end of the horizon); no behaviour difference.
3. **Accepted.** UUIDv7 byte order is creation order (the same order as `TagRule.Before`).
4. **Accepted** for the smoke test (the tester runs it). Run the coverage command in the next
   pass and report the numbers for `service`, `receivable`, `report`, `history`.

### R1 (blocker) — a repayment tagged with several persons is split only among the tags asked for
`receivable/receivable_data.go` `linesOf` passes to `ListByTags` only the tags being
computed: the page's person tags in `ListReceivables`, the one tag in `ListReceivableLines`.
`service.ReceivableLines` splits an income among the assignments it **receives**, so:
- `GET /receivables/:tagId` always credits the **whole** income to that person (an income of
  100.01 tagged Luiza and Bob shows 100.01 repaid on both detail pages);
- `GET /receivables` gives the whole income to each person when they fall on different pages
  (`pageSize=1`), and the right split only when they share a page.
The money total depends on pagination — this contradicts ADR 0023 (Q6) and is a
money-number bug.

**Fix:**
- `linesOf` always loads the assignments of **every** person tag of the user
  (`Tags.ListByUser(..., TagFilter{IsPerson:&true}, repository.All)` → IDs → `ListByTags`),
  computes the lines once, and the callers keep only the lines of the tags they show
  (`ListReceivableLines`: `l.TagID == tagID`; `ListReceivables`: `SummarizeReceivables` already
  ignores other tags). Keep the early return only when the user has no person tag.
- Document the requirement on `service.ReceivableInput.Assignments`: "the live assignments of
  **all** the user's person tags: an income is split among every person tag on it".

**Tests first (additions):**
- `tests/internal/application/receivable/list_receivable_lines_test.go`: two person tags on one
  income of 100.01 → the detail page of each shows one RECEIVED line of 50.01 / 50.00 (creation
  order), and `itemAmount` 100.01.
- `tests/internal/application/receivable/list_receivables_test.go`: same data, `pageSize=1` →
  page 1 and page 2 `repaid` are 50.01 and 50.00 (by name order of the tags vs creation
  order — assert per tag), and the same with `pageSize=20`.

### Nits
- **N1** `presentation/api/v1/build_deps.go`: the local `history := history.Loader{…}` shadows
  the package name; rename it (e.g. `loader`).
- **N2** `tests/internal/presentation/api/v1/projection_controller_test.go`
  (`TestProjectionIgnoresReceivableTagging`) uses `newReceivableScenario` from
  `receivable_controller_test.go`. Move the scenario builder to a new `helpers_test.go` in
  that directory (CLAUDE.md: shared fixtures go there). Moving a helper is mechanical; list
  it in the report.

### Review 2 (2026-12-09) — approved
R1, N1 and N2 are done. The SE checked them. Committed test files still have additions only:
`git diff --numstat -- core/tests` shows 0 deletions. The N2 move only touched files created
in this phase. Ruling on the unused `service.ReceivableLine.IsRepayment`
(`receivables.go:40`, 0% coverage): **remove it** (dead exported code; `Item.IsIncome()`
already says the same). This is a nit. It doesn't block the tester and can go in with the
next pass's fixes or now with no test change.

## 10. Pass 1 fixes

Tester pass 1 found **no failures**. The user asked to fix its two observations. Owner:
**backend-developer**. Write the tests first. No ADR: ADR 0014 and this plan already say
page ≥ 1 and pageSize 1–100, so F2 is a bug fix, not a changed decision.

### F1 — `"installment": null` on detail lines: missing test (no code bug found)
`receivable/dto/receivable_line_dto.go:26` already has `json:"installment,omitempty"`, and
the mapper only sets it for installments. `seriesId` and `share` are `omitempty` too. The
other pointer fields of this phase are all `omitempty` as well (`ReceivableDTO.color`,
`TagTotalDTO.color`; `ProjectionItemDTO.installment` and `InvoiceRowDTO.installment` were
already `omitempty`). So Go never writes `null` here. The `null` the tester saw is most likely
`jq '.installment'` on a missing key, which prints `null`.
- **Test first (addition)** in `tests/internal/presentation/api/v1/receivable_controller_test.go`:
  decode the raw page body into `map[string]any`. For a cash-expense line, a recurring line and
  a repayment line, assert the **key is absent**: `installment` on all three, `seriesId` on the
  cash line, `share` on the repayment. On an installment line, assert `installment == "1/3"`.
- If the test fails, add `omitempty` to the field it names; that is the fix. If it passes, it
  stays as a guard and nothing else changes. Report which of the two happened.

### F2 — explicit `page=0` / `pageSize=0` must be a 422 (bug, every listing)
**Cause.** `appdto.PageRequestDTO` has `int` fields, so "absent" and "0" both bind to 0, and
`application.ParsePage` turns 0 into the default.

**Fix.**
- `appdto.PageRequestDTO.Page` / `PageSize` become `*int` (`form:"page"`/`form:"pageSize"`;
  Gin binds pointer fields from the query).
- `ParsePage`: `nil` → the default. Any given value must be in range (`Page` 1…`MaxPageNumber`,
  `PageSize` 1…`MaxPageSize`), else a 422 as today. The zero `PageRequestDTO{}` still means
  "defaults", so in-process callers and `pagination_test.go:14` keep working.
- `pagination.go:26` is the only production reader. No swag change: `@Param page minimum(1)`
  is already documented. Regenerate the docs anyway and confirm the diff is empty.

**`?page=abc` → keep 400 `bad_request`.** `shared.RespondBadRequest` is documented as "the
body or query string can't be decoded at all". It is the same answer a malformed JSON body
gets, and `?limit=abc` on the projection gives it too. Values that decode but break a rule
are 422; input that doesn't decode into the DTO's types is 400. An existing test pins this
(`tests/internal/presentation/api/v1/expense_controller_test.go:92`). Changing it would mean
redefining 400 for every endpoint, for no benefit to the user.

**Tests first (additions):**
- `tests/internal/application/pagination_test.go`: `Page: Ptr(0)` → validation error;
  `PageSize: Ptr(0)` → validation error; nil → defaults.
- `tests/internal/presentation/api/v1/expense_controller_test.go`: add
  `"/api/v1/expenses?page=0"` and `"?pageSize=0"` → 422 to the map. Do this as new cases in a
  new test function; don't edit the existing map literal. Also add one case each on
  `/receivables`, `/tags` and `/reports/tags` (`?pageSize=0` → 422) in their controller test
  files. Keep "no parameters → page 1, size 20" as is (already pinned at
  `expense_controller_test.go:85`).

**Existing committed tests that must change (mechanical only, because of the `int → *int`
type change):** every assertion and expected value stays the same. Only `Page: 3` becomes
`Page: ts.Ptr(3)` (or a local `ptr` helper where `ts` isn't imported). **SE-approved as
mechanical; list each in the report:**
- `tests/internal/application/pagination_test.go:18` and `:22-23` (the literals in the "bad"
  table);
- `tests/internal/application/expense/list_expenses_test.go:114`;
- `tests/internal/application/bank/list_banks_test.go:21`;
- `tests/internal/application/tag/list_tags_test.go:22, :26, :47`;
- `tests/internal/application/tagrule/list_tag_rules_test.go:33, :38, :42`;
- the uncommitted tests of this phase (`receivable/`, `report/`) likewise.

No existing test asserts that an explicit 0 gives the defaults (`grep` for `page=0`,
`pageSize=0`, `Page: 0`). The only HTTP hit is `report_controller_test.go:34`,
`?page=0&pageSize=1000`, which is already a 422 and stays one. So **no assertion flips**, and
no user approval is needed beyond the user's request for this fix. If any other existing test
breaks, stop and report it.

**Open question for the user (scope):** the projection's `?limit=0` has the same bug: it is
treated as the default 12 (`projection/dto/get_projection_request_dto.go:13`, `Limit int`). The
same fix (`*int`, explicit 0 → 422) would need mechanical edits at
`tests/internal/application/projection/get_projection_test.go:75, :129, :130`. Recommendation:
include it, for consistency. It stays **out** of this pass unless the user says yes.
→ **Resolved (user, 2026-12-09): included in this pass.** `GetProjectionRequestDTO.Limit`
becomes `*int`: nil means 12; 0, a negative value or more than 24 is a 422; `limit=abc` stays
400. The three mechanical edits in `get_projection_test.go` are approved on the same terms as
the others.

### Verification
As in section 7. In addition:
- run `curl -s '…/receivables?pageSize=0'` and `?page=0` and check for 422;
- run `?page=abc` and check for 400;
- with no parameters, check for 200 with page 1 and size 20;
- check the raw JSON of a cash line for the absence of the key, e.g.
  `jq 'has("installment")'` → `false`.

### Review 3 (2026-12-09): approved
- **Test integrity.** Every edit to a committed test file is either a type-only
  `ts.Ptr(...)` wrap at exactly the approved lines, or a new test. Approved lines:
  `pagination_test.go:18, :22-23`, `list_expenses_test.go:114`, `list_banks_test.go:21`,
  `list_tags_test.go:22, :26, :47`, `list_tag_rules_test.go:33, :38, :42`,
  `get_projection_test.go:75, :129, :130`. In those lines no assertion or expected value
  changed. The one added import, `ts` in `pagination_test.go`, is mechanical too.
- **F1.** The guard test passed on the first run, so there was no code bug (`jq` prints
  `null` for a missing key).
- **F2.** `ParsePage` and `GetProjection` treat nil as the default and validate any value
  that is given. No other production code builds a `PageRequestDTO` or reads `Limit`.
- **Nit (not blocking).** `TestListingsRejectExplicitZeroPages` covers four controllers, but
  it sits in `expense_controller_test.go`. Move it to a new
  `tests/internal/presentation/api/v1/routes_test.go`, the mirror of `routes.go`, which
  mounts every listing. It can go in the commit's last touch-up or the next pass.
- **To confirm.** The developer's report doesn't say whether
  `go generate ./internal/presentation/docs/...` left an empty diff. Only query DTOs changed
  and the `@Param` lines are the same, so it should be empty. The tester checks this with
  `git status --short internal/presentation/docs` after regenerating.

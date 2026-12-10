# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Personal expenses tracker (Brazilian context: BRL amounts, credit-card "faturas", Portuguese naming in the Python code). Early stage — a monorepo with three independent parts and no root build. The root `docker-compose.yaml` only runs Postgres for `core`.

| Dir | Stack | State |
|---|---|---|
| `core/` | Go 1.27.5, Gin, GORM + PostgreSQL, goose migrations, JWT + Argon2id, swag (OpenAPI) (module `github.com/jorgeloch/expreses_tracker/core` — note the `expreses` typo, it is the real import path) | REST API, built in phases. Phases 1 (foundation + user auth), 2 (banks, bank accounts, cards, expenses with installments, incomes and recurring expenses with recurrence rules) and 3 (monthly projection) are done, and so is the asynchronous invoice import. Phase 4 is done: 4a (tags and tag rules) and 4b (receivables and the per-tag report). Every response uses one envelope and every listing is paginated. See `docs/plans/tags.md` and ADRs 0016, 0019, 0020 and 0021 for tags, and `docs/plans/receivables.md` and ADRs 0022 and 0023 for receivables. |
| `front/` | Angular 21 with SSR (Express), Tailwind v4, Vitest, pnpm | Unmodified CLI scaffold, no routes yet. **To be replaced** by Next.js (App Router) + HeroUI + MVVM ([ADR 0017](docs/adr/0017-nextjs-heroui-mvvm-front-end.md)); the Angular commands below apply until then. |
| `scripts/faturas/` | Python 3.13, `uv`, `pypdf` | Credit-card statement (PDF) parser, in progress. |

## Agents and workflow

Work is done by four project subagents (`.claude/agents/`), orchestrated by the main session:
`software-engineer` (opus — designs, writes plans in `docs/plans/` and ADRs in `docs/adr/`, reviews diffs, never writes code), `backend-developer` (sonnet — `core/`, `scripts/faturas/`), `frontend-developer` (sonnet — `front/`) and `tester` (sonnet — runs every suite, E2E and exploratory tests, writes nothing).

A feature loops **design → build (TDD) → SE review → tester** until the tester finds no failures; the user approves the plan first and asks for the commit at the end. Every agent follows `.claude/AGENT_DIRECTIVES.md` (SOLID/clean architecture, TDD, never changing an existing test without approval, no git writes, privacy, ADRs, report format). Architectural decisions are recorded in `docs/adr/` (index in its README) — read the relevant ones before changing the architecture.

## Commands

**core (Go)** — run from `core/`. `go.mod` requires Go 1.27.5; an older local Go downloads that toolchain automatically (`GOTOOLCHAIN=auto`).
```bash
docker compose up -d postgres                   # from the repo root; creates `expenses` and `expenses_test`
cp .env.example .env && set -a && source .env && set +a
go run ./cmd/api                                # applies pending migrations on startup
go build ./... && go vet ./...
go test ./...                                   # DB integration tests skip unless TEST_DATABASE_URL is set
go test ./tests/internal/application/user -run TestLoginUser   # single test
go test -coverpkg=./internal/... ./...         # coverage (tests live in tests/, outside the code packages)
go test -short ./...                            # skips the slow default-parameter Argon2 test
go generate ./internal/presentation/docs/...    # regenerate the OpenAPI doc of each version after changing a contract
```
Swagger UI: http://localhost:8080/swagger/v1/index.html (turned off with `DOCS_ENABLED=false`).

**front (Angular)** — run from `front/`, use pnpm:
```bash
pnpm install
pnpm start                 # ng serve, http://localhost:4200
pnpm build                 # production build to dist/front (browser + server)
pnpm test                  # Vitest via @angular/build:unit-test
pnpm test --include src/app/app.spec.ts   # single spec file
pnpm serve:ssr:front       # run built SSR server (PORT env, default 4000)
pnpm exec prettier --write .              # printWidth 100, single quotes
```

**scripts/faturas (Python)** — run from `scripts/faturas/` (imports are absolute `src.…`, so the package root must be the cwd):
```bash
uv sync
uv run python -m src.main a.pdf b.pdf [-o out.csv]   # one CSV for all PDFs; prints its path (temp file if no -o)
uv run pytest                                        # tests use synthetic lines, never real statements
uv run pytest tests/test_interpretadores.py::test_inter
uv run python -m src.teste examples/Nubank_2026-11-08.pdf   # dump raw PDF text lines (layout mode) when writing a parser
```
CSV columns: `bank,date,value,description,card,installments,type`. `value` is always positive, `type` (`compra`/`estorno`/`encargo`) says what the row is, and payments of the previous invoice are left out.

## Architecture

### core — DDD / clean architecture
Dependencies point inward: `presentation` → `application` → `domain`, with `infrastructure` implementing the ports.
- `internal/domain/` — no framework imports.
  - `valueobject/`: `ID` (UUIDv7), `Money` (**signed int64 cents**; `ParseMoney("98.16")` never uses floats; `Split(n)` spreads leftover cents), `YearMonth` (the "competence" month; `AddMonths`, `YearMonthRange`).
  - `valueobject/` also has `Recurrence` (`WEEKLY`/`MONTHLY`/`YEARLY`, every N, `Start` anchor, inclusive optional `End`). **Only the rule is stored, never the occurrences**: the n-th date is computed from the anchor (day clamped to the month, so a day-31 rule doesn't drift), `SplitAt` cuts a series with no gap or overlap. Dates are UTC midnight (`DateOf`, `ParseDate`, `FormatDate`).
  - `entity/`: `User`, `Bank` (fixed list seeded by migration), `BankAccount` (closing/due days; `InvoiceCompetence` says which bill a purchase goes to — on/after closing day → next bill; due day ≤ closing day → one more month), `Card` (4 last digits), `Expense` (cash or credit; credit needs an account, card optional; `REFUND` counts negatively), `Installment`, `Income` (standalone or recurring, flag must match the fields), `RecurringExpense` (optionally charged to an account/card), `OccurrenceOverride` (one occurrence's new amount or skip), `MonthlySummary` (one projected month, computed, never stored). Editing a series "from date D" ends the current row and starts a new one with the same `SeriesID`.
  - `service/`: pure functions — `GenerateInstallments` (Money.Split + consecutive competences), `ExpandOccurrences` (rule + overrides → occurrences in a range), `ProjectionItems`/`Project` (the projection, below) and the invoice ones (`ResolveInvoiceCompetence`, `Reconcile`, `ExpenseFromInvoiceRow`).
  - `domainerr/`: sentinel categories (`ErrValidation`, `ErrNotFound`, `ErrConflict`, `ErrUnauthorized`). Wrap them (`domainerr.Validation(...)`); `shared.RespondError` (presentation/api/shared) maps them to 422/404/409/401, and anything else becomes a logged 500.
  - `repository/`: one interface per file; every method takes `ctx` and is scoped to the user ID. Listings take a `repository.Page` and return `Paged[T]{Items, Total}`; internal callers that compute over a whole listing (projection, reconciliation) pass `repository.All`.
- `internal/application/` — ports (`TxManager`, `PasswordHasher`, `TokenIssuer`, one per file) and `actor/`. The auth middleware puts the user ID in the context with `actor.WithUser`, and use cases read it with `actor.Require` (→ 401 when missing). Shared helpers: `ParseResourceID` (a malformed ID is a 404, not a 422), `ParseDateRange` (max 10 years), `ParseRecurrence`/`ToRecurrenceDTO`, and the `Clock` port (`Today()`; fixed in tests — a series can only be edited in place before its first occurrence).
  - One package per module (`user/`, …) with **one use case per file** (`register_user.go` → `RegisterUser` struct with `Execute`). Shared helpers of a module get their own file (`current_user.go`, `errors.go`).
  - Use case inputs/outputs are DTOs in **`<module>/dto/`, one struct per file**, named `<UseCaseName>RequestDTO` / `<UseCaseName>ResponseDTO` (file `register_user_request_dto.go`). DTOs that belong to no entity go in the global `application/dto/`.
  - DTOs are also the HTTP schemas: they carry `json` and swag tags (`example`, `minLength`, …) and end with `//@name PublicName`. Mark required fields with `validate:"required"`, not `binding:`, so missing fields reach the domain's 422. Use cases return DTOs, never entities (e.g. `UserDTO` has no password hash); mapping lives in the module (`user_mapper.go`). Money is a decimal string and months are `YYYY-MM` in JSON.
  - **Listings are paginated**: the request DTO embeds `appdto.PageRequestDTO` (`?page=&pageSize=`, defaults 1/20, max 100), `application.ParsePage` validates it, and the use case returns `appdto.PageDTO[T]` (`{items, page, pageSize, totalItems, totalPages}`) via `MapPage` (repository pages) or `SlicePage` (lists computed in memory: occurrences, series).
- `internal/infrastructure/persistence/` — GORM models (no GORM tags in the domain) with mappers. **Every model embeds `AuditModel`**: GORM callbacks fill `created_by`/`updated_by` from `actor.From(ctx)`, and **every delete goes through `SoftDelete`**, which sets `deleted_at` + `deleted_by` (the account erasure and purge, in the LGPD bullet below, are the only exceptions). Repositories must get their connection with `conn(ctx, db)` so they join `TxManager` transactions and the callbacks see the actor. The schema comes only from goose SQL migrations in `migrations/` (embedded and run at startup, never AutoMigrate). Uniqueness rules are partial indexes `WHERE deleted_at IS NULL`. Add new models to `Models()`; `TestModelsMatchSchema` checks them against the migrated tables.
- `internal/presentation/` — the HTTP layer (Gin), split by concern and versioned:
  - `docs/v1/` is the **contract**: one controller interface per file (`UserController`) whose methods carry the swag annotations (`@Summary`, `@Router` relative to `@BasePath /api/v1`, …). `doc.go` has the general API info and the `go:generate` line. swag runs with `--parseFuncBody` so it reads annotations on interface methods. The generated spec goes to `docs/v1/swagger/` (committed, instance name `v1`). **No HTTP schemas here**: bodies are the application DTOs, referenced as `dto.XxxRequestDTO`. When a new module's DTO dir is added, append it to the `--dir` list in `doc.go`.
  - `api/v1/` is the **implementation**: one controller per file implementing its `docs/v1` interface (`var _ docs.UserController = UserController{}`), `routes.go` (`Deps`, `Mount`, `BasePath`) and `build_deps.go` (`BuildDeps(Repositories, Services)`, used by both `main.go` and the test server, so the wiring can't diverge). Controllers bind JSON straight into the use case's request DTO and write its response DTO.
  - `api/shared/`: things every version uses. **Every JSON response is an envelope** `{status: "success"|"error", message, data, timestamp}`: controllers call `shared.Respond(c, status, dto, err)` (never `c.JSON`), `RespondError` maps the domain errors to 422/404/409/401/503 with `data: {code}` (anything else becomes a logged 500), and the router's 404/405 use it too. Not wrapped: 204s, the SSE streams, `/healthz`. Also `RequireAuth`, `RequireActiveUser` and the SSE helpers.
  - Annotations compose the envelope: `{object} shared.Response{data=dto.X}`, listings `{object} shared.Response{data=shared.Page{items=[]dto.X}}` plus `@Param page`/`pageSize`, errors `shared.ErrorResponse`. `shared.Page` mirrors the generic `PageDTO` because swag can't reference generics (`TestPageSchemaMatchesPageDTO` keeps them in sync).
  - `api/router.go` mounts each version, `/healthz` (unversioned, undocumented) and `/swagger/v1/*any`.
  - A new version means `docs/v2` + `api/v2`, mounted side by side. `TestOpenAPIMatchesRoutes` (tests/internal/presentation/docs/v1) fails when the v1 routes and the doc differ, so run `go generate ./internal/presentation/docs/...` after any change.
- Passwords are hashed with Argon2id (`auth.Argon2Hasher`, RFC 9106 second recommended parameters, PHC string format). `Matches` reads the parameters from the stored hash, so the defaults can be raised without breaking existing hashes.
- `tests/internal/testsupport/` — in-memory fakes (one per repository, built on the generic `Table[T]` with soft delete; `NewRepositories()` bundles them), `NewTagger(repos)` (a `tagging.Tagger` over the tag fakes), `NewHistory(repos)` (a `history.Loader` over the fakes), `InMemoryAccountData` (records `Erase`/`Purge`, soft-deletes the user's rows in the fakes), `NoTx`, `PlainHasher`, `UserContext`/`FixedClock`/`Ptr`/`MustID`/`MustDate`/`MustMoney`, `Items`/`Rows` (unwrap a page in assertions), and `NewServer`/`Call`/`CallList`/`CallPage`/`CallEnvelope`/`MustCall`, which build the real router on top of those fakes for HTTP tests. `Call` checks the envelope and returns its `data`; `CallList` returns a page's items. Persistence tests truncate every table except the seeded `banks`.
- **Tests live in `tests/`, mirroring `internal/`, one test file per source file** (`internal/application/user/register_user.go` → `tests/internal/application/user/register_user_test.go`, package `user_test`). They only see exported names, so test through the public API (persistence tests read audit columns with raw SQL). Shared fixtures go in a `helpers_test.go` in the same dir. Never put `_test.go` files inside `internal/`.
- **LGPD** (ADRs 0024, 0025): `DELETE /me` is one transaction: `user.DeleteMe` calls `IAccountDataRepository.Erase`, then anonymizes and soft-deletes the user. `Erase` (`persistence/account_data_repository.go`, raw SQL, the one place that lists every user table) locks the user row, then soft-deletes **every row the user owns, already-deleted ones too** (earlier `deleted_at`/`deleted_by` are kept) and scrubs the free text (`''`, `'0000'` for card digits, `'erased'` for tag/rule names, NULL for statement card digits). Amounts and dates stay until the purge. `TestAccountDataCoversEveryTable` fails when a new model has no entry, so **a new table with user data must be added to `erasure` and `purgeOrder`**. `shared.RequireActiveUser` (use case `user.CheckActiveUser`) runs after `RequireAuth` on every authenticated route, so the token of a deleted account gets 401. `InvoiceImportRepository.Update` saves status and rows in one transaction, so an erased import gets no rows written back.
- **Operator commands** (`cmd/accounts`, logic in `presentation/cli`, run by hand; they print counts only; run them against `expenses_test`, never the dev DB, unless the user asks): `go run ./cmd/accounts erase-deleted` re-runs the erasure on every deleted account (idempotent; backfill and safety net), and `go run ./cmd/accounts purge -older-than <duration>` hard-deletes, one account per transaction, the accounts deleted longer ago than that (`0s` = all; flag required, no default, no scheduler). The purge is the only hard delete in the system.
- **Projection** (`application/projection`, `GET /projection`, `GET /projection/:month`):
  - `service.ProjectionItems` turns the whole history into signed items, each counted once in its month: incomes and cash expenses by date, credit installments on their bill, recurring occurrences by date or, when charged to an account, on that account's bill (`InvoiceCompetence`). `service.Project` sums them per month with a breakdown (income standalone/recurring; expenses cash/recurring/one bill per account; refunds informational). `previousBalance` is the net of everything before the first month, so pages are independent.
  - Range: `from`/`to` default to the current month; `to` is lowered to current + `MaxMonthsAhead` (11); `from` is raised to the month of the first record; pages of `limit` months (default 12, max 24) chain through `page.next`. Months are flagged PAST/CURRENT/FUTURE with the `Clock`.
  - The loader reads everything up to the last month on each request (no snapshots).
- **Tags** (`application/tag`, `application/tagrule`, `application/tagging`; ADRs 0016, 0019-0021):
  - Tags are per user with case-insensitive unique names; a person tag can carry a share (percent or fixed amount) of an expense or recurring expense (never of an income). Items hold tags in `tag_assignments` (source MANUAL or RULE, an optional rule ID, the share, and a `dismissed` flag). Series tags attach to the `SeriesID`; the item a share is measured against is the series' latest segment.
  - `tagging.Tagger` is the one place that touches the three tag ports: `TagNew` (create), `Refresh`/`RefreshWith` (rules over existing items), `Suggest` (preview, nothing stored), `Set` (manual replace; **every removed tag is dismissed**, so rules don't bring it back), `Remove` (item deleted), `Load`/`LoadOne`, `Matching` (the `?tags=&tagMatch=any|all` filter), `Validate`, `CheckRefs`. Use cases take it as a field.
  - Share rule (`service.ValidateAssignments`, exact integer math): `sum(fixed)*10000 + sum(bps)*amount <= amount*10000`, a shareless person tag counting as 100%. A manual overflow is a 422; a rule's overflow is skipped silently. Person to normal is a 409 while shares use the tag.
  - Rules run on create (expense, income, recurring expense), in the invoice preview (`suggestedTags` on MISSING/UNKNOWN_CARD rows, computed live), on confirm (rows without `tags`; with `tags` exactly those as MANUAL; bad tags roll back everything) and on `POST /tag-rules/apply {from?, to?}` (returns `{added, updated, removed}`). **Never on edit**: editing, stopping or splitting a series keeps its tags; a recurring-expense edit that lowers the amount below a fixed share is a 422 and saves nothing (validated before writing).
  - Deleting a rule (directly, or through deleting its bank account or card, which also deletes rules with a condition on them) converts the tags it gave to MANUAL (`DetachRules`), keeping the shares. Deleting a tag removes it from items and rules. `PUT /expenses|incomes|recurring-expenses/:id/tags` replaces the tags and returns the item.
- **Receivables and tag report** (`application/receivable`, `application/report`, `application/history`; ADRs 0022, 0023):
  - `history.Loader.Load(ctx, user, until)` is the shared loader of the whole history (accounts, expenses with installments, incomes, recurring segments, overrides) returning `service.ProjectionData`, plus `MaxMonthsAhead` (11). The projection, receivables and the report all build on `service.ProjectionItems(data, until)`, so every number agrees with the projection item by item; modules don't import each other, so the loader lives in this non-module package (a `History history.Loader` field, like `Tagger`).
  - Computed on read, nothing stored. `ITagAssignmentRepository.ListByTags(ctx, user, tagIDs)` returns the live assignments of the tags (every kind).
  - `GET /receivables` pages **every person tag** by name (zeros included) with `due`, `upcoming`, `repaid`, `balance = due - repaid` (negative = paid ahead; no `expected` total). `GET /receivables/:tagId` lists the lines, newest first, with `from`/`to` (months) and `status` filters; a malformed, unknown, other user's or **non-person** tag is a 404.
  - `service.ReceivableLines` rules: an owed line on a bill (installment, recurring occurrence charged to an account) is DUE when its bill month is at most the current month, any other when its date is at most today, else UPCOMING. Every remaining installment counts; recurring occurrences and recurring incomes only up to current + 11. Expenses: the person's part of the whole purchase is computed once (`ShareParts`: percent rounded half up, fixed = the amount) and split like the installments (leftover cents first). Recurring: per occurrence after overrides (percent rounded per occurrence, fixed capped at the occurrence, skipped owes nothing). A refund tagged with the person is a negative line; an untagged one doesn't count. Incomes tagged with a person are repayments (RECEIVED when dated up to today, else EXPECTED and not summed); with several person tags the amount is split equally, by tag ID order. `SummarizeReceivables` sums DUE, UPCOMING and RECEIVED.
  - `GET /reports/tags?from&to` pages **every tag** by name with `expenses` and `incomes` totals (`service.TagTotals`) over the months (default the current one): full item amounts (not shares), refunds subtract, an item counts in each of its tags. `to` after current + 11 or before `from` is a 422 (not lowered).
- **Invoice import** (`application/invoiceimport`) runs in the background:
  - **Upload:** `POST /bank-accounts/:id/invoices` (multipart `file`, optional `competence`) checks the file (`%PDF-`, `IMPORT_MAX_BYTES`), stores it with the `FileStore` port, saves a QUEUED `InvoiceImport`, submits a `Job` to the `JobQueue` port, and answers 202 with the execution ID. A full queue is a 503 (`domainerr.ErrUnavailable`).
  - **The job** (`ProcessInvoiceImport`) moves the import QUEUED → EXTRACTING (the `InvoiceParser` port) → PROCESSING (`service.ResolveInvoiceCompetence`, the most common bill of the single purchases; then `service.Reconcile`, count-based matching against `IExpenseRepository.ListByBills` and then against the occurrences of recurring expenses charged to the account — same amount and card, ±3 days — so a subscription is MATCHED, not added twice; an expected occurrence that wasn't charged is EXTRA) → CONCLUDED with the preview rows, or FAILED with a user-facing reason. It saves and publishes (`ProgressHub`) every step, writes with `context.WithoutCancel` plus the actor, and always deletes the PDF.
  - **Progress:** `GET /imports/:id/events` is Server-Sent Events (`shared.StartSSE`/`WriteSSE`). `WatchInvoiceImport` subscribes before reading the snapshot and skips statuses already seen; the stream closes after a final status. `GET /imports/:id` is for polling.
  - **Confirm:** `POST /imports/:id/confirm {rows: [{position, tags?}]}` adds the chosen (at least one; `rows: []` is a 422 and the import stays CONCLUDED) MISSING/UNKNOWN_CARD rows in one transaction (`service.ExpenseFromInvoiceRow`: k/N becomes the whole N-installment purchase; unknown cards are created) and sets `expenses.source_import_id`.
  - `IInvoiceImportRepository.Update` only applies a valid transition (`ImportStatus.Predecessors()`) and returns ErrConflict otherwise, so double confirmations and races fail cleanly.
  - Infrastructure:
    - `queue.WorkerPool` (`IMPORT_WORKERS`/`IMPORT_QUEUE_SIZE`; recovers panics; `Shutdown` drains, then cancels);
    - `progress.Hub` (in memory, per process);
    - `tempfiles.Store` (a 0700 dir);
    - `faturas.SubprocessParser` runs `FATURAS_CMD -m src.main <pdf> -o <csv>` in `FATURAS_DIR` with `IMPORT_TIMEOUT`, in its own process group so a timeout also kills the Python child of `uv`; `faturas.ReadCSV` maps the CSV.
  - The queue is in memory, so at startup `main.go` marks leftover in-progress imports FAILED (`FailInterrupted`) and cleans the temp dir. On shutdown the request context is canceled first (ending the SSE streams), then the pool gets the rest of the 30s grace period.
  - Tests use `testsupport.NewImportKit` (FakeParser, `ManualQueue` whose jobs run on `RunAll`, the real hub and temp store).

### scripts/faturas — statement extraction pipeline
Layered the same way (`domain/`, `application/`, `infrastructure/`), names in Portuguese. `ExtrairFaturaUseCase` (`application/extrair_fatura_usecase.py`) runs the pipeline:
1. `ExtratorFactory.para(fatura)` picks an `Extrator` by file extension (only `.pdf`) → raw text lines.
2. `InterpretadorFactory.para(texto)` picks the bank-specific `Interpretador` whose `reconhece(texto)` matches. Exactly one must match, otherwise `LayoutNaoReconhecidoError`.
3. `Interpretador.interpretar(linhas)` → `list[LinhaFatura]`, payments included. Each interpreter matches dated lines with a regex and skips everything else; `utils_brl.py` holds the shared value/month parsing and the `classificar` keyword rules for `TipoLancamento`.
4. The use case drops `PAGAMENTO` rows and `EscritorCSV` writes the CSV.

Layout quirks: Nubank transaction lines have no year (it comes from the `FATURA DD MMM YYYY` header, and a month later than the invoice month means the previous year), and only lines after `TRANSAÇÕES DE` count. Inter gets the card from the latest `CARTÃO ****NNNN` header and stops at `Próxima fatura`; its `Total CARTÃO` line sums debits only.

Adding a bank = new `Interpretador` subclass with a `BANCO` name, registered in `InterpretadorFactory._INTERPRETADORES`. Domain value objects are frozen `slots` dataclasses that validate in `__post_init__`.

`examples/` (gitignored) holds real personal statements — don't publish or paste their contents elsewhere.

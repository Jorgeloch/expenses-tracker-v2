# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Personal expenses tracker (Brazilian context: BRL amounts, credit-card "faturas", Portuguese naming in the Python code). Early stage — a monorepo with three independent parts and no root build. The root `docker-compose.yaml` only runs Postgres for `core`.

| Dir | Stack | State |
|---|---|---|
| `core/` | Go 1.27.5, Gin, GORM + PostgreSQL, goose migrations, JWT + Argon2id, swag (OpenAPI) (module `github.com/jorgeloch/expreses_tracker/core` — note the `expreses` typo, it is the real import path) | REST API, built in phases. Phase 1 (foundation + user auth) is done; see the approved plan in `~/.claude/plans/` for phases 2–5 (bank accounts/cards/expenses/recurrence, projection, tags/receivables, invoice import). |
| `front/` | Angular 21 with SSR (Express), Tailwind v4, Vitest, pnpm | Unmodified CLI scaffold, no routes yet. |
| `scripts/faturas/` | Python 3.13, `uv`, `pypdf` | Credit-card statement (PDF) parser, in progress. |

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
  - `entity/`: `User` is the new-style entity. `Expense`, `Installment`, `Card`, `FixedExpense`, `Income`, `RecurringIncome` and `MonthlySummary` are pre-plan code, to be reworked in phase 2.
  - `domainerr/`: sentinel categories (`ErrValidation`, `ErrNotFound`, `ErrConflict`, `ErrUnauthorized`). Wrap them (`domainerr.Validation(...)`); `shared.RespondError` (presentation/api/shared) maps them to 422/404/409/401, and anything else becomes a logged 500.
  - `repository/`: interfaces. New-style ones (`IUserRepository`) take `ctx` and are scoped to the user.
- `internal/application/` — ports (`TxManager`, `PasswordHasher`, `TokenIssuer`, one per file) and `actor/`. The auth middleware puts the user ID in the context with `actor.WithUser`, and use cases read it with `actor.From`.
  - One package per module (`user/`, …) with **one use case per file** (`register_user.go` → `RegisterUser` struct with `Execute`). Shared helpers of a module get their own file (`current_user.go`, `errors.go`).
  - Use case inputs/outputs are DTOs in **`<module>/dto/`, one struct per file**, named `<UseCaseName>RequestDTO` / `<UseCaseName>ResponseDTO` (file `register_user_request_dto.go`). DTOs that belong to no entity go in the global `application/dto/`.
  - DTOs are also the HTTP schemas: they carry `json` and swag tags (`example`, `minLength`, …) and end with `//@name PublicName`. Mark required fields with `validate:"required"`, not `binding:`, so missing fields reach the domain's 422. Use cases return DTOs, never entities (e.g. `UserDTO` has no password hash); mapping lives in the module (`user_mapper.go`). Money is a decimal string and months are `YYYY-MM` in JSON.
- `internal/infrastructure/persistence/` — GORM models (no GORM tags in the domain) with mappers. **Every model embeds `AuditModel`**: GORM callbacks fill `created_by`/`updated_by` from `actor.From(ctx)`, and **every delete goes through `SoftDelete`**, which sets `deleted_at` + `deleted_by`. Repositories must get their connection with `conn(ctx, db)` so they join `TxManager` transactions and the callbacks see the actor. The schema comes only from goose SQL migrations in `migrations/` (embedded and run at startup, never AutoMigrate). Uniqueness rules are partial indexes `WHERE deleted_at IS NULL`. Add new models to `Models()`; `TestModelsMatchSchema` checks them against the migrated tables.
- `internal/presentation/` — the HTTP layer (Gin), split by concern and versioned:
  - `docs/v1/` is the **contract**: one controller interface per file (`UserController`) whose methods carry the swag annotations (`@Summary`, `@Router` relative to `@BasePath /api/v1`, …). `doc.go` has the general API info and the `go:generate` line. swag runs with `--parseFuncBody` so it reads annotations on interface methods. The generated spec goes to `docs/v1/swagger/` (committed, instance name `v1`). **No HTTP schemas here**: bodies are the application DTOs, referenced as `dto.XxxRequestDTO`. When a new module's DTO dir is added, append it to the `--dir` list in `doc.go`.
  - `api/v1/` is the **implementation**: one controller per file implementing its `docs/v1` interface (`var _ docs.UserController = UserController{}`), and `routes.go` (`Deps`, `Mount`, `BasePath`). Controllers bind JSON straight into the use case's request DTO and write its response DTO.
  - `api/shared/`: things every version uses. `RespondError` maps the domain errors to 422/404/409/401 (anything else becomes a logged 500), plus `ErrorResponse` and the `RequireAuth` middleware.
  - `api/router.go` mounts each version, `/healthz` (unversioned, undocumented) and `/swagger/v1/*any`.
  - A new version means `docs/v2` + `api/v2`, mounted side by side. `TestOpenAPIMatchesRoutes` (tests/internal/presentation/docs/v1) fails when the v1 routes and the doc differ, so run `go generate ./internal/presentation/docs/...` after any change.
- Passwords are hashed with Argon2id (`auth.Argon2Hasher`, RFC 9106 second recommended parameters, PHC string format). `Matches` reads the parameters from the stored hash, so the defaults can be raised without breaking existing hashes.
- `tests/internal/testsupport/` — in-memory fakes (repositories, `NoTx`, `PlainHasher`) and `NewServer`/`Call`, which build the real router on top of those fakes for HTTP tests.
- **Tests live in `tests/`, mirroring `internal/`, one test file per source file** (`internal/application/user/register_user.go` → `tests/internal/application/user/register_user_test.go`, package `user_test`). They only see exported names, so test through the public API (persistence tests read audit columns with raw SQL). Shared fixtures go in a `helpers_test.go` in the same dir. Never put `_test.go` files inside `internal/`.
- LGPD: `DELETE /me` anonymizes the personal data and soft-deletes the account, in one transaction.

### scripts/faturas — statement extraction pipeline
Layered the same way (`domain/`, `application/`, `infrastructure/`), names in Portuguese. `ExtrairFaturaUseCase` (`application/extrair_fatura_usecase.py`) runs the pipeline:
1. `ExtratorFactory.para(fatura)` picks an `Extrator` by file extension (only `.pdf`) → raw text lines.
2. `InterpretadorFactory.para(texto)` picks the bank-specific `Interpretador` whose `reconhece(texto)` matches. Exactly one must match, otherwise `LayoutNaoReconhecidoError`.
3. `Interpretador.interpretar(linhas)` → `list[LinhaFatura]`, payments included. Each interpreter matches dated lines with a regex and skips everything else; `utils_brl.py` holds the shared value/month parsing and the `classificar` keyword rules for `TipoLancamento`.
4. The use case drops `PAGAMENTO` rows and `EscritorCSV` writes the CSV.

Layout quirks: Nubank transaction lines have no year (it comes from the `FATURA DD MMM YYYY` header, and a month later than the invoice month means the previous year), and only lines after `TRANSAÇÕES DE` count. Inter gets the card from the latest `CARTÃO ****NNNN` header and stops at `Próxima fatura`; its `Total CARTÃO` line sums debits only.

Adding a bank = new `Interpretador` subclass with a `BANCO` name, registered in `InterpretadorFactory._INTERPRETADORES`. Domain value objects are frozen `slots` dataclasses that validate in `__post_init__`.

`examples/` (gitignored) holds real personal statements — don't publish or paste their contents elsewhere.

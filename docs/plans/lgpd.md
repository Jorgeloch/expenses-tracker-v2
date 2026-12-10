# Plan: LGPD account erasure (core)

Branch `feature/lgpd`, from the committed Phase 4b. Back-end only (`core/`); the front
(ADR 0017) is not built yet. Status: **every question of section 2.2 answered by the user
(2026-12-09), all with the recommendation; the plan is final and waits for the user's
approval.** ADRs [0024](../adr/0024-account-erasure-scrub-soft-delete-and-purge.md) and
[0025](../adr/0025-reject-tokens-of-deleted-accounts.md) are Proposed.

## 1. Context

`DELETE /me` is the LGPD right to erasure (art. 18, VI). Today it only touches the `users`
row. The tags phase found that the rest of the account stays behind; the user deferred that
gap to this change. Reading the code (`application/user/delete_me.go`,
`persistence/user_repository.go`, the migrations) shows the gap is wider than tags:

1. **Nothing but the user row is deleted.** The use case comment and the OpenAPI text say
   "financial records are kept (soft-deleted) for the legal retention period", but no code
   soft-deletes them: every bank account, card, expense, income, series, import, tag, rule
   and assignment of a deleted user stays **live**, with its free text (descriptions copied
   from real statements, nicknames, and person tags holding third parties' names).
2. **The token keeps working.** `shared.RequireAuth` only checks the JWT signature and expiry
   (`JWT_TTL`, 24 h by default). Only the `user` module checks that the account still exists
   (`findActiveUser`, whose comment says "a valid token for a deleted account must not be
   able to do anything"). For up to 24 h after `DELETE /me`, the same token can still list,
   create and change data under the deleted account, and anything it creates is never
   erased.
3. **Leftovers in the dev DB** (counts only, read-only query on 2026-12-09): 1 live user,
   14 deleted users, and under the deleted ones 204 live expenses and 46 live tags.

Intended outcome: after `DELETE /me`, nothing that identifies the user or a third party is
left readable in the database for that account, every row the user owned is soft-deleted in
the same transaction, the old token stops working on every route, in-flight imports can't
write anything back, and there is a supported way to clean up the accounts already deleted
and an operator command hard-deletes erased accounts after a retention window the operator
gives.

## 2. Decisions

### 2.1 Inventory: what holds personal or user-owned data, and what `DELETE /me` does today

"Free text" = typed by the user or copied from a statement; the columns to scrub.

| Table | Owner link | Personal / free-text columns | Other user data | Today on `DELETE /me` |
|---|---|---|---|---|
| `users` | id | `name`, `email`, `password_hash` | — | anonymized + soft-deleted |
| `bank_accounts` | `user_id` | `nickname` | bank, closing/due days | **untouched (live)** |
| `cards` | `user_id` | `nickname`, `last_digits` (partial card number) | account | **untouched** |
| `expenses` | `user_id` | `description` | amount, date, method, kind, account/card, import link | **untouched** |
| `installments` | via `expense_id` | — | amounts, bill months | **untouched** |
| `incomes` | `user_id` | `description` | amount, date or rule | **untouched** |
| `recurring_expenses` | `user_id` | `description` | amount, rule, account/card | **untouched** |
| `occurrence_overrides` | via `income_id` / `recurring_expense_id` | — | date, amount, skipped | **untouched** |
| `invoice_imports` | `user_id` | `file_name` (the uploaded name may hold a name), `error` (may quote the parser's message) | status, months | **untouched** |
| `invoice_import_rows` | via `import_id` | `description` (lines of a real statement), `card_digits` | date, amount, kind, matches | **untouched** |
| `tags` | `user_id` | `name` (person tags = **third parties' names**), `color` | `is_person` | **untouched** |
| `tag_rules` | `user_id` | `name`, `description_value`, `description_normalized` | priority, conditions | **untouched** |
| `tag_rule_actions` | via `rule_id` | — | tag, share | **untouched** |
| `tag_assignments` | `user_id` | — (who-owes-whom through the tag) | share, source, dismissed | **untouched** |
| `banks` | global seed | — | — | not user data; never touched |
| Audit `created_by`/`updated_by`/`deleted_by` (every table) | — | the user's UUID only (a pseudonym); rows of a user are only ever written by that user or the system | — | unchanged; stays pointing at the soft-deleted `users` row |
| Temp files (`tempfiles.Store`: the PDF and the parser's CSV) | job | full statement | — | removed when the job ends (`defer`), and the dir is cleaned at startup; nothing tied to `DELETE /me` |
| Logs (`slog`) | — | IDs only (checked: the import job logs import IDs and errors, never rows) | — | n/a |
| Progress hub (memory) | — | statuses only | — | n/a |

Already soft-deleted rows matter too: a tag deleted earlier still holds its name, a dismissed
assignment still exists, a deleted expense still has its description. **Erasure must cover
rows that were deleted before** (they are invisible to GORM's default scope, so the code must
use `Unscoped`/raw SQL).

### 2.2 Questions — resolved (user, 2026-12-09)

The user chose the recommendation on every question; sections 3–7 implement exactly this
scope (the "(Q2)"/"(Q3)" markers below only say which answer a piece comes from — every one
of them is **in scope**):
- **Q1 → (a).** Soft-delete every row the user owns and scrub its free text, in the same
  transaction as the anonymization.
- **Q2 → yes.** `cmd/accounts purge -older-than <duration>`: flag required, no default, no
  scheduler.
- **Q3 → (a).** `cmd/accounts erase-deleted`, run by the user on the dev DB.
- **Q4 → yes.** `RequireActiveUser` in this change (ADR 0025).
- **Q5 → no per-job cancel.** Soft-deleted imports stop the job; atomic import `Update`.
- **Q6 → out of scope.** Data export gets its own plan later.
- **Q7 → no** password re-check on `DELETE /me`.
- **Q8 → no** operator erase-by-email.
- **Test change approved:** the mechanical fixture edit in
  `core/tests/internal/application/user/helpers_test.go` (section 5).

The analysis behind each question is kept below for the record.

- **Q1 — What happens to the account's data on `DELETE /me`.**
  (a) **Recommended:** in the same transaction, **soft-delete every row the user owns and
  scrub its free text** (table in 3.1); keep the non-identifying numbers (amounts, dates,
  bank, days, statuses) until the purge (Q2). Fits ADR 0005 (audit trail, soft deletes),
  idempotent, one request.
  (b) Hard-delete everything in the request: simplest privacy story, but breaks ADR 0005's
  "every delete is soft" in the request path and leaves no `deleted_by` trail.
  (c) Soft-delete only, no scrubbing: the gap the tags phase found (third parties' names,
  statement lines) stays readable in the DB. Not recommended.
- **Q2 — Purge (hard delete after a retention window): in scope?**
  **Recommended: yes**, as an operator command `go run ./cmd/accounts purge -older-than
  <duration>` (no scheduler, no default: the flag is required), hard-deleting every row of
  accounts soft-deleted before the cutoff, one account per transaction. Rationale: after
  (a), amounts and dates keyed by the user's UUID are **pseudonymous, not anonymous**, so
  under the LGPD they are still personal data; keeping them only makes sense while a
  retention reason exists. Note: the current text "kept for the legal retention period"
  assumes an obligation a personal tracker probably doesn't have (art. 16 lists the
  exceptions) — **the user decides the window** (e.g. 30 days in normal use; `0s` for the
  dev cleanup). With "no", the command and `IAccountDataRepository.Purge/ListDeletedUsers`
  drop out and ADR 0024 loses its purge part.
- **Q3 — Backfill of accounts deleted before this change** (the 14 in the dev DB).
  (a) **Recommended:** `go run ./cmd/accounts erase-deleted` re-runs the erasure on every
  soft-deleted account (idempotent; also the safety net for the race in 2.3 D7). The user
  runs it on the dev DB (agents never delete data outside the test DB, directive 4).
  (b) A goose data migration doing the same in SQL: automatic everywhere, but a second copy
  of the scrub rules that would drift from the Go one.
- **Q4 — Reject the tokens of deleted accounts on every route** (ADR 0025).
  **Recommended: yes, in this change** — it is a hole in the existing feature (gap 2 above).
  Costs one primary-key lookup per authenticated request. Alternative: shorter `JWT_TTL`
  only (narrows the window, doesn't close it) or a token denylist (more state for the same
  effect).
- **Q5 — In-flight imports of the user.**
  **Recommended:** no per-job cancellation. Erasure soft-deletes the imports, which already
  neutralizes the job: a QUEUED job finds no import and stops; a running job's next status
  save matches no live row (`ErrConflict`), so it saves no rows and publishes FAILED; the PDF
  and CSV are always removed when the job ends (at most `IMPORT_TIMEOUT` later). To close
  the one race (status saved, then rows inserted by a separate statement), the import
  repository's `Update` writes status and rows in **one transaction**, and the erasure locks
  the user and the imports before touching the rows (D7). Alternative: `JobQueue.Cancel(id)`
  to kill the parser at once — new port method, pool bookkeeping, little gain (≤ 60 s).
- **Q6 — Data export (access/portability, art. 18 II and V).**
  **Recommended: out of scope**, its own plan later (`GET /me/export`, one JSON document of
  everything). Access is already covered by the listings; portability is a separate feature
  with its own contract decisions (format, size, async or not).
- **Q7 — Ask for the password again on `DELETE /me`.**
  **Recommended: not now.** It is now irreversible, so re-authentication is good practice,
  but it changes the contract (a body on DELETE) and two existing tests
  (`TestDeleteMe`, `TestUserFlow` send no password) — a sensitive test change. The front's
  confirmation dialog covers accidental clicks; a stolen token can already do a lot.
  If wanted, it becomes its own small change.
- **Q8 — Operator erasure by email** (`cmd/accounts erase -email`), for a request made
  outside the app (no password reset exists).
  **Recommended: not now** — the dev leftovers are already deleted accounts (Q3 covers
  them). Easy to add later on top of the same port.

### 2.3 Decided in this plan

| # | Decision | Where |
|---|---|---|
| D1 | One new port **`repository.IAccountDataRepository`** (file `domain/repository/account_data.go`) owns "everything a user has": `Erase`, `ListDeletedUsers` and `Purge`. One persistence file lists every table, so a new table is one place to update — and a guard test fails when it isn't (section 6). Per-repository `EraseByUser` methods (13 methods, 13 fakes) lost: the policy would be spread over the code. | ADR 0024 |
| D2 | **Scrub values** (constraints allow them; placeholders where `<> ''` is enforced): text → `''`; `cards.last_digits` → `'0000'`; `invoice_import_rows.card_digits` → `NULL`; `invoice_imports.error` → `''` when not NULL (keeps `failed_has_error`); `tags.name`, `tag_rules.name` → `'erased'`; `tags.color` → `''`; `tag_rules.description_value/_normalized` → `''` when not NULL (keeps the shape check and the "has a condition" check). `users` keeps `entity.User.Anonymize` as today. | ADR 0024 |
| D3 | `Erase` touches **every** row of the user, live or already deleted, with `deleted_at = COALESCE(deleted_at, now())`, `deleted_by = COALESCE(deleted_by, :actor)` (rows deleted earlier keep who/when), and `updated_at = now()`, `updated_by = :actor` (the scrub is a change). `:actor` is `actor.From(ctx)`, NULL for the operator command. Idempotent. | ADR 0024 |
| D4 | `DeleteMe` order, one transaction: `findActiveUser` → `AccountData.Erase` → `Anonymize` + `Users.Update` → `Users.SoftDelete`. An `Erase` error rolls everything back; nothing is half-erased. Response stays **204**, no contract change. | this plan |
| D5 | **Active-user check on every authenticated route**: new use case `user.CheckActiveUser` (reads the actor, `findActiveUser`, `ErrUnauthorized` when gone) and new middleware `shared.RequireActiveUser(checker)` mounted right after `RequireAuth` on the `authed` group. `RequireAuth` and its tests don't change. A deleted account's token gets **401** with the usual envelope everywhere (SSE included, before the stream starts). | ADR 0025 (Q4) |
| D6 | Operator command **`core/cmd/accounts`** (composition root like `cmd/api`, reads `DATABASE_URL`, runs pending migrations, prints only counts): `erase-deleted` (Q3) and `purge -older-than D` (Q2). Logic lives in use cases `user.EraseDeletedAccounts` and `user.PurgeDeletedAccounts`, one account per transaction, stopping at the first error and reporting how many were done. | ADR 0024 |
| D7 | **Concurrency.** `Erase` first takes `SELECT … FROM users WHERE id = ? FOR UPDATE` (blocks concurrent inserts of that user, which take a key-share lock through their FK), then erases `invoice_imports` before `invoice_import_rows`. `InvoiceImportRepository.Update` writes status + rows in one transaction (joining the caller's when there is one). Residual race: a request that passed the active-user check just before the erasure commits can insert one live row afterwards; `erase-deleted` and the purge catch it. | ADR 0024 |
| D8 | `ProcessInvoiceImport` logs "import not found" (erased while queued) at **Info**, not Error: it is now an expected outcome. No other change to the job. | this plan |
| D9 | No migration: no schema change. Erasure queries run unscoped by `user_id` (seq scans at this scale are fine; the existing user indexes are partial on live rows). | this plan |
| D10 | Docs: `DeleteMe` and `User.Anonymize` comments, the `DELETE /me` swag `@Description` ("erases the account: personal data anonymized, every record soft-deleted with its text scrubbed, the token stops working; nothing can be recovered"), and CLAUDE.md's LGPD line + the `cmd/accounts` commands. OpenAPI regenerated. | this plan |

## 3. Domain and API contract

### 3.1 What erasure does, per table (Q1 (a))

All in `persistence/account_data_repository.go`, unscoped, scoped to the user:

| Table | Rows | Soft-delete | Scrub |
|---|---|---|---|
| `users` | id | by `DeleteMe` (unchanged) | `Anonymize` (unchanged) |
| `invoice_imports` | `user_id` | yes | `file_name = ''`, `error = ''` if not NULL |
| `invoice_import_rows` | `import_id IN (imports of user)` | yes | `description = ''`, `card_digits = NULL` |
| `tag_assignments` | `user_id` | yes | — |
| `tag_rule_actions` | `rule_id IN (rules of user)` | yes | — |
| `tag_rules` | `user_id` | yes | `name = 'erased'`, description value/normalized `''` if not NULL |
| `tags` | `user_id` | yes | `name = 'erased'`, `color = ''` |
| `installments` | `expense_id IN (expenses of user)` | yes | — |
| `expenses` | `user_id` | yes | `description = ''` |
| `occurrence_overrides` | parent in the user's incomes / recurring expenses | yes | — |
| `incomes` | `user_id` | yes | `description = ''` |
| `recurring_expenses` | `user_id` | yes | `description = ''` |
| `cards` | `user_id` | yes | `nickname = ''`, `last_digits = '0000'` |
| `bank_accounts` | `user_id` | yes | `nickname = ''` |

Purge (Q2) hard-deletes in FK order: `tag_assignments`, `tag_rule_actions`, `tag_rules`,
`tags`, `invoice_import_rows`, `installments`, `occurrence_overrides`, `expenses`,
`invoice_imports`, `incomes`, `recurring_expenses`, `cards`, `bank_accounts`, `users`.

### 3.2 Ports and use cases

```go
// domain/repository/account_data.go
// IAccountDataRepository reaches every row a user owns, in every table (LGPD erasure).
type IAccountDataRepository interface {
    // Erase locks the user row, then soft-deletes every row the user owns (live or already
    // deleted; earlier deletions keep their deleted_at/deleted_by) and scrubs its free text.
    // It doesn't touch the users row. Idempotent.
    Erase(ctx context.Context, userID valueobject.ID) error
    // ListDeletedUsers returns the IDs of accounts soft-deleted before `before`, oldest first. (Q2/Q3)
    ListDeletedUsers(ctx context.Context, before time.Time) ([]valueobject.ID, error)
    // Purge hard-deletes every row of a soft-deleted user, the users row last.
    // domainerr.ErrConflict when the user is live, ErrNotFound when absent. (Q2)
    Purge(ctx context.Context, userID valueobject.ID) error
}
```

Application (`application/user/`, one use case per file):
- `delete_me.go` — `DeleteMe{Users, AccountData, Tx}` (new field), order D4.
- `check_active_user.go` — `CheckActiveUser{Users}.Execute(ctx) error`.
- `erase_deleted_accounts.go` — `EraseDeletedAccounts{AccountData, Tx}.Execute(ctx, dto.EraseDeletedAccountsRequestDTO{Before}) (dto.EraseDeletedAccountsResponseDTO{Erased int}, error)`.
- `purge_deleted_accounts.go` — `PurgeDeletedAccounts{AccountData, Tx}.Execute(ctx, dto.PurgeDeletedAccountsRequestDTO{Before}) (dto.PurgeDeletedAccountsResponseDTO{Purged int}, error)`.
  The DTOs are operator-only (no swag `@name`, not in any route).

Presentation:
- `api/shared/require_active_user.go` — `type ActiveUserChecker interface{ Execute(ctx) error }`
  and `RequireActiveUser(ActiveUserChecker) gin.HandlerFunc` (`RespondError` + abort on
  error).
- `api/v1/routes.go` — `Deps.CheckActiveUser user.CheckActiveUser`;
  `authed := v1.Group("", shared.RequireAuth(deps.Tokens), shared.RequireActiveUser(deps.CheckActiveUser))`.
- `api/v1/build_deps.go` — `Repositories.AccountData`; wires `DeleteMe.AccountData` and
  `CheckActiveUser`.
- `docs/v1/user_controller.go` — new `@Description` for `DELETE /me`; regenerate.

Infrastructure:
- `persistence/account_data_repository.go` (D1–D3, D7, purge order 3.1).
- `persistence/invoice_import_repository.go` — `Update` atomic (D7).
- `cmd/accounts/main.go` — subcommands, flags, counts printed.
- `cmd/api/main.go` — passes `persistence.AccountDataRepository{DB}`.

HTTP contract: **no route, body or status changes**. Behaviour change: any authenticated route
with a deleted account's token → 401 `{status:"error", data:{code:"unauthorized"}}` (the
same lowercase code `RespondError` already returns on the user routes; the first version of
this plan wrote it in capitals by mistake).

## 4. Work split

Back-end developer only. Independent pieces (can be done in any order or in parallel):
1. **Erasure port + persistence** (`account_data.go`, `account_data_repository.go`, its
   Postgres test, the testsupport fake) — everything else builds on the port.
2. **Active-user check** (`CheckActiveUser`, middleware, routes, HTTP tests) — independent of 1.
3. **Atomic import `Update`** + the Info log (D8) — independent.
Then, after 1: `DeleteMe` change (and the approved fixture edit, section 5),
`EraseDeletedAccounts`, `PurgeDeletedAccounts`, `cmd/accounts` (`erase-deleted`,
`purge -older-than`, flag required), the `DELETE /me` description + `go generate`, and
CLAUDE.md (LGPD line, `cmd/accounts` commands, ADRs 0024/0025). Everything in sections 3
and 6 is in scope, the "(Q2)"/"(Q3)" items included. Out of scope: data export, a password
re-check, erase-by-email, per-job cancellation, any scheduler.

Front-end developer: nothing (the front isn't built). Tester: section 7.

testsupport (support code, not test cases): `InMemoryAccountData` (new, records calls,
injectable error, and soft-deletes the user's rows in the fakes so HTTP tests see an empty
account), `Repositories.AccountData` and `V1()` wiring.

## 5. Existing tests that change

- `core/tests/internal/application/user/helpers_test.go` — the shared fixture builds
  `user.DeleteMe{Users, Tx}`; it must also set the new `AccountData` field (a
  `testsupport.InMemoryAccountData`), or `TestDeleteMe` panics on a nil port. **Mechanical**:
  `TestDeleteMe`'s assertions don't change. **Approved by the user (2026-12-09)** — only this
  edit; any other change to an existing test still needs approval.
- No other existing test case is expected to change: `TestUserFlow` (204, then 401 on
  `GET /me`), `TestUserRepositoryAnonymizeAndDelete`, `require_auth_test.go`, the import
  tests and `TestOpenAPIMatchesRoutes` keep passing as written. If the active-user middleware
  breaks a test that mints a token for an unregistered user, the developer stops and reports
  (none found: every HTTP test logs in through `RegisterAndLogin`).
- Q7 was answered "no", so `TestDeleteMe` and `TestUserFlow` stay as they are.

## 6. Test plan (TDD — write these first)

**Persistence (Postgres, `TEST_DATABASE_URL`)**
- `tests/internal/infrastructure/persistence/account_data_repository_test.go`
  - `TestAccountDataErase`: users A and B, each with one row in **every** user table,
    including an already-deleted tag, a dismissed assignment, a deleted expense, a FAILED
    import with `error`, a CONCLUDED import with rows (a card digit), a rule with a
    description condition, an override on each parent kind. `Erase(A)` inside a
    `TxManager` with A as actor → raw SQL: every A row has `deleted_at` set, free text equals
    the D2 placeholders, rows deleted earlier keep their original `deleted_at`/`deleted_by`,
    new ones have `deleted_by = A`; every B row unchanged; constraints hold (the UPDATEs
    succeed). Second `Erase(A)` succeeds and changes nothing.
  - `TestAccountDataCoversEveryTable` (guard): a map table → "rows of user" SQL used by the
    test above; its keys must equal the table names of `persistence.Models()` minus `users`
    and `banks`. A new model without an erasure entry fails here.
  - `TestAccountDataEraseWithoutActor`: `deleted_by`/`updated_by` NULL (operator command).
  - (Q2) `TestAccountDataPurge`: after erasing and soft-deleting A, `Purge(A)` → zero rows of
    A in every table including `users`; B intact; `Purge(B)` while live → `ErrConflict`;
    unknown → `ErrNotFound`.
  - (Q2/Q3) `TestAccountDataListDeletedUsers`: cutoff honoured, live users never listed,
    oldest first.
- `invoice_import_repository_test.go` (new test function): `Update` of a soft-deleted import
  → `ErrConflict` and no rows inserted; a CONCLUDED update with rows that fails on insert
  leaves the status unchanged (atomicity; e.g. two rows with the same position).

**Application (fakes)**
- `tests/internal/application/user/delete_me_test.go` (new test functions; `TestDeleteMe`
  untouched): `Erase` is called once with the user's ID before the user is soft-deleted; an
  `Erase` error is returned and the user is neither anonymized nor deleted; an unknown /
  already deleted user → `ErrUnauthorized` and no `Erase`.
- `check_active_user_test.go`: active → nil; deleted → `ErrUnauthorized`; no actor →
  `ErrUnauthorized`.
- (Q3) `erase_deleted_accounts_test.go`: erases every listed account (count), each in the
  transaction, stops and reports at the first error.
- (Q2) `purge_deleted_accounts_test.go`: passes the cutoff, purges each listed account,
  count, stops at the first error.
- `tests/internal/application/invoiceimport/process_invoice_import_test.go` (new test
  functions): import erased while QUEUED → job returns, PDF removed, parser not run, nothing
  published as CONCLUDED; erased while EXTRACTING (fake parser erases mid-run) → no rows
  stored, PDF removed, a FAILED event published, the import stays deleted.

**Presentation**
- `tests/internal/presentation/api/shared/require_active_user_test.go`: checker error → 401
  envelope with `unauthorized`, next handler not called; nil → next called.
- `tests/internal/presentation/api/v1/user_controller_test.go` (new test function
  `TestDeleteMeRevokesEverything`): register, create a bank account, an expense and a
  person tag; `DELETE /me` → 204; with the same token `GET /expenses`, `GET /tags`,
  `POST /tags`, `GET /receivables`, `GET /imports/:id/events` → 401 each; re-registering
  the same email gives an account whose listings are empty.
- `TestOpenAPIMatchesRoutes` keeps passing after `go generate`.

**Coverage target:** every new file covered; `go test -coverpkg=./internal/... ./...`.

## 7. Verification

From `core/`:
```bash
go build ./... && go vet ./...
go generate ./internal/presentation/docs/...      # DELETE /me description changed
TEST_DATABASE_URL=postgres://expenses:expenses@localhost:5432/expenses_test?sslmode=disable go test ./...
go test -coverpkg=./internal/... ./...
git diff --stat -- tests/                          # only helpers_test.go among existing files
```

**Smoke test (tester; dev API on :8080, throwaway users with random emails, print only
statuses and counts):**
1. Register users A and B (emails `smoke-<random>@example.invalid`). For A: a bank account
   with a nickname, a card, a credit expense in 3 installments, an income, a recurring
   expense charged to the account plus one override, a person tag and a normal tag, a rule
   with a description condition, `PUT /expenses/:id/tags`. For B: one expense and one tag.
   (Invoice tables are covered by the persistence test; uploading a real statement is not
   part of the smoke unless the user says so.)
2. `DELETE /me` as A → 204. With A's token: `GET /expenses`, `POST /tags`, `GET /me` → 401.
3. As B: `GET /expenses`, `GET /tags` → counts unchanged.
4. psql (read-only, counts only) — every line must show `0|0`:
```sql
\set uid '<A user id>'
SELECT 'users', count(*) FILTER (WHERE deleted_at IS NULL),
       count(*) FILTER (WHERE name <> '' OR password_hash <> '' OR email <> 'deleted-' || id || '@anon.invalid')
  FROM users WHERE id = :'uid'
UNION ALL SELECT 'bank_accounts', count(*) FILTER (WHERE deleted_at IS NULL), count(*) FILTER (WHERE nickname <> '') FROM bank_accounts WHERE user_id = :'uid'
UNION ALL SELECT 'cards', count(*) FILTER (WHERE deleted_at IS NULL), count(*) FILTER (WHERE nickname <> '' OR last_digits <> '0000') FROM cards WHERE user_id = :'uid'
UNION ALL SELECT 'expenses', count(*) FILTER (WHERE deleted_at IS NULL), count(*) FILTER (WHERE description <> '') FROM expenses WHERE user_id = :'uid'
UNION ALL SELECT 'installments', count(*) FILTER (WHERE i.deleted_at IS NULL), 0 FROM installments i JOIN expenses e ON e.id = i.expense_id WHERE e.user_id = :'uid'
UNION ALL SELECT 'incomes', count(*) FILTER (WHERE deleted_at IS NULL), count(*) FILTER (WHERE description <> '') FROM incomes WHERE user_id = :'uid'
UNION ALL SELECT 'recurring_expenses', count(*) FILTER (WHERE deleted_at IS NULL), count(*) FILTER (WHERE description <> '') FROM recurring_expenses WHERE user_id = :'uid'
UNION ALL SELECT 'occurrence_overrides', count(*) FILTER (WHERE o.deleted_at IS NULL), 0 FROM occurrence_overrides o
  WHERE o.income_id IN (SELECT id FROM incomes WHERE user_id = :'uid') OR o.recurring_expense_id IN (SELECT id FROM recurring_expenses WHERE user_id = :'uid')
UNION ALL SELECT 'invoice_imports', count(*) FILTER (WHERE deleted_at IS NULL), count(*) FILTER (WHERE file_name <> '' OR coalesce(error, '') <> '') FROM invoice_imports WHERE user_id = :'uid'
UNION ALL SELECT 'invoice_import_rows', count(*) FILTER (WHERE r.deleted_at IS NULL), count(*) FILTER (WHERE r.description <> '' OR r.card_digits IS NOT NULL)
  FROM invoice_import_rows r JOIN invoice_imports i ON i.id = r.import_id WHERE i.user_id = :'uid'
UNION ALL SELECT 'tags', count(*) FILTER (WHERE deleted_at IS NULL), count(*) FILTER (WHERE name <> 'erased' OR color <> '') FROM tags WHERE user_id = :'uid'
UNION ALL SELECT 'tag_rules', count(*) FILTER (WHERE deleted_at IS NULL),
       count(*) FILTER (WHERE name <> 'erased' OR coalesce(description_value, '') <> '' OR coalesce(description_normalized, '') <> '') FROM tag_rules WHERE user_id = :'uid'
UNION ALL SELECT 'tag_rule_actions', count(*) FILTER (WHERE a.deleted_at IS NULL), 0 FROM tag_rule_actions a JOIN tag_rules r ON r.id = a.rule_id WHERE r.user_id = :'uid'
UNION ALL SELECT 'tag_assignments', count(*) FILTER (WHERE deleted_at IS NULL), 0 FROM tag_assignments WHERE user_id = :'uid';
```
   The same query with `user_id IN (SELECT id FROM users WHERE deleted_at IS NOT NULL)` is
   the check for every deleted account after step 5.
5. **Run by the user, not by an agent** (directive 4 — dev DB): `go run ./cmd/accounts
   erase-deleted` → prints how many accounts were erased (expected: the 14 old ones + A);
   rerun the step-4 query over every deleted account → all `0|0`. Then, if the user
   wants the dev leftovers gone for good, `go run ./cmd/accounts purge -older-than 0s` → prints how many were purged; then
   `SELECT count(*) FROM users WHERE deleted_at IS NOT NULL` → 0.
6. Tester's exploratory checks: `DELETE /me` twice with the same token (second → 401); an
   import uploaded right before `DELETE /me` (with a synthetic, non-personal PDF only) ends
   with no rows and no temp file left in the import dir.

## 8. SE review, pass 1 (2026-12-09) — approved

Deviations from the build, ruled:
- **CLI in `internal/presentation/cli/accounts.go`**, `cmd/accounts/main.go` only wires: accepted
  (the CLI is a presentation adapter, like the HTTP controllers; it is unit-tested).
- **`cmd/accounts` reads only `DATABASE_URL`** (not `config.Load`, which needs `JWT_SECRET`
  etc.): accepted. Arguments are parsed after connecting and migrating: nit, see below.
- **Erasure job tests in `process_invoice_import_erasure_test.go`**: accepted as a nit (CLAUDE.md
  asks one test file per source file; move them into `process_invoice_import_test.go` when that
  file is next touched).
- **401 code `unauthorized`**: correct; the plan was wrong (fixed in 3.2 and 6).
- **`InvoiceImportRepository.Create` made transactional too**: accepted (same reason as `Update`).
- `TestDeleteMeRevokesEverything` was not seen red on its own; by construction it fails without
  the middleware (`GET /expenses` would be 200) and without `Erase` (no deleted rows in the
  fakes). Accepted.

Nits for a later touch (non-blocking): `cmd/accounts` should validate the arguments before
connecting and migrating; CLAUDE.md's persistence bullet says the erasure is "above" but the
LGPD bullet is below it; `InMemoryAccountData.eraseRows` reads `Incomes.Rows` /
`RecurringExpenses.Rows` without the table's lock.

# Plan: Phase 4a, tags and tag rules (core)

Branch `feature/tags`. Scope approved by the user (section "PAUSED: Phase 4a" of the
high-level plan in `~/.claude/plans/`) and recorded in [ADR 0016](../adr/0016-tags-and-tag-rules.md).
This plan turns it into a buildable, test-first sequence and reviews the code already
written. Back-end only: the front (ADR 0017) is out of scope for 4a.

## 1. Context

The user labels expenses, incomes and recurring expenses with free tags. **Person** tags
(someone who can owe money) can carry a **share** of an expense; Phase 4b (receivables, tag
reports) will read them. **Tag rules** tag items automatically on create, in the invoice
import preview and on demand. Listings filter by tags.

Some of the code already exists, written before the agent loop and **without tests**: the domain
(value objects, entities, `service/tagging.go`, repository ports), the persistence (migration
00007, three repositories, the expense filter), the in-memory fakes, the global tag DTOs and
`application/tagging`. Section 6 starts by back-filling tests for that code (fixing what they
expose) before building the rest.

Intended outcome: every route of section 4 works with the envelope and pagination, the OpenAPI
doc is regenerated, every unit has tests, and the smoke test (section 8) passes.

## 2. Decisions

From ADR 0016 (accepted, not reopened): tags per user with case-insensitive unique names;
expenses tagged one by one, incomes and recurring expenses **per series** (`SeriesID`); a
share is a percent or a fixed amount, none = 100%; rules (account, card, description
conditions; tag + share actions; priority) run on create, in the preview and on `apply`,
never on edit; rule tags the user removes are **dismissed**; manual tags are never touched by
rules; deleting a tag removes it everywhere and disables rules left with no actions;
`?tags=&tagMatch=any|all` filter.

New in this plan:

| # | Decision | Where |
|---|---|---|
| D1 | Tag operations live in the shared `application/tagging.Tagger`; each item module has its own `Set<Item>Tags` use case calling it; shared DTOs in `application/dto`. | Accepted [ADR 0019](../adr/0019-shared-tagging-service.md) |
| D2 | Person shares are checked with exact arithmetic (no per-share rounding); a manual overflow is a 422; a rule tag that would overflow is skipped silently; person→normal is a 409 while assignments **or rule actions** of the tag carry a share. | Accepted [ADR 0020](../adr/0020-person-share-arithmetic.md) |
| D3 | `PUT …/:id/tags` returns the **item's DTO** (with its `tags`), not a bare list, so no unpaginated array is a response body. | this plan |
| D4 | `tags` is always present (possibly `[]`) on `Expense`, `Income`, `IncomeOccurrence`, `RecurringExpense`, `RecurringExpenseOccurrence`; loaded in bulk once per page. | this plan |
| D5 | Limits: at most 20 tags per item (`MaxItemTags`, 422), 20 actions per rule (exists), 20 tags in a filter (exists). | this plan |
| D6 | A rule's card condition implies its account: the API accepts `cardId` alone and the application fills `bankAccountId` from the card; giving both requires the card to belong to the account (422). The domain keeps "card needs account" as an invariant. | this plan |
| D7 | `POST /tag-rules/apply {from?, to?}`: each bound optional (`YYYY-MM-DD`, inclusive); targets expenses dated in the range and the series with a segment active in it; no 10-year cap (it's a write over the user's own data). One transaction; returns `{added, updated, removed}`. | this plan |
| D8 | Suggested tags in the preview are computed live on `GET /imports/:id` (status `CONCLUDED` only, rows `MISSING`/`UNKNOWN_CARD` only), for the same item the confirm would create (account of the import, the row's card — none for `UNKNOWN_CARD` —, description, amount `row × N` for `k/N`). Never stored. | this plan |
| D9 | Confirm body becomes `rows: [{position, tags?}]`. `tags` omitted → the rules run on the new expense (RULE tags, same as create); `tags` given, even `[]` → exactly those as MANUAL tags (validated like `PUT …/tags`; a failure rolls back the whole confirm). The rows without `tags` are refreshed in **one** `Tagger.Refresh` call (rules listed once). | this plan |
| D10 | Editing a series (`PATCH`, `stop`, split "from date D") never runs the rules: the new segment shares the `SeriesID`, so it already has the series' tags. Only `Create*` runs them. | this plan (follows ADR 0016) |
| D11 | Deleting a bank account or a card soft-deletes the rules with a condition on it (same transaction). `DeleteCard` gains a `Tx`. | high-level plan |
| D12 | The persistence keeps the WIP shape: `tag_assignments.user_id` (series IDs have no FK, so scoping needs the column), `dismissed` on the soft-deleted row, `ITagRuleRepository.ListByTag` + `entity.TagRule.RemoveTag` instead of a repo `RemoveTag`, and the WIP `ITagAssignmentRepository` methods (`ListByItems`, `ListDismissed`, `Create`, `Update`, `Remove(dismiss)`, `DeleteByItems`, `DeleteByTag`, `ItemsWithTags`, `CountShares`), plus `DetachRules` and rule IDs returned by `DeleteByBankAccount`/`DeleteByCard` (Q1). | accepted deviation from the high-level plan |

### Open questions — resolved (user, 2026-12-09)

The user approved this plan and ADRs 0019/0020 and answered every question. Nothing in
section 5 or 6 is held back any more. Q1 and Q2 are recorded in
[ADR 0021](../adr/0021-rule-deletion-and-dismissals.md).

- **Q1 → (c). Tags of a deleted rule become MANUAL.** When a rule is deleted — directly
  (`DELETE /tag-rules/:id`) or by the cascade of deleting a bank account or card — its live
  RULE assignments get `source = MANUAL`, `rule_id = NULL` in the same transaction, so their
  history (and 4b receivables) is kept and rules never touch them again. Disabling a rule does
  **not** convert anything: `apply` then removes its tags as usual.
  - New port method `ITagAssignmentRepository.DetachRules(ctx, userID, ruleIDs) (int64, error)`
    (real + fake), and `ITagRuleRepository.DeleteByBankAccount` / `DeleteByCard` return the
    IDs of the rules they deleted (`([]valueobject.ID, error)`), so the use case can detach
    them. Order in each Tx: delete the rules, then `DetachRules`.
- **Q2 → yes. Every tag the user removes by hand is dismissed**, MANUAL or RULE. In
  `Tagger.Set`, every current assignment not listed in the body goes through
  `Remove(…, dismiss=true)`; the `dropped` branch disappears. Re-adding it by hand still
  clears the dismissal. Deleting a tag or an item is not "removing by hand": those stay
  `DeleteByTag` / `DeleteByItems` (not dismissed).
- **Q3 → refuse with 422.** `UpdateIncome`/`UpdateRecurringExpense` (in place or split) that
  change the amount re-check the series' tags with `ValidateAssignments` against the new
  amount; an overflow is a 422 ("lower the person shares first") and nothing is saved. Only
  recurring expenses can have shares, but the check runs through the same helper for both.
- **Q4 → out of 4a.** `DELETE /me` stays as it is. **Known gap:** person tag names (third
  parties' personal data), tag rules and assignments are not anonymized or deleted when the
  user deletes the account; a separate LGPD change will cover every module's data at once.
  The developer must not add tag handling to `DeleteMe` in this phase.
- **Q5 → approved.** The developer may make exactly these edits to existing tests — request
  bodies/helper and mechanical field additions only, **assertions unchanged** — and must list
  each one in the report:
  - `core/tests/internal/presentation/api/v1/invoice_import_controller_test.go:155` and `:159`
    — bodies `{"rows":[1,2]}` / `{"rows":[0]}` become `{"rows":[{"position":1},{"position":2}]}`
    / `{"rows":[{"position":0}]}`; assertions unchanged.
  - `core/tests/internal/application/invoiceimport/confirm_invoice_import_test.go:14-15` —
    the `confirmRequest(id, rows []int)` helper maps positions to the new row DTO; test cases
    unchanged.
  - Mechanical, assertions unchanged: the fixtures that build use cases with struct literals
    gain the new fields (`Tagger`, `Tags`/`TagRules`, `Tx`) —
    `tests/internal/application/{expense,income,recurringexpense,invoiceimport,bankaccount,card}/helpers_test.go`.

## 3. Review of the work in progress

Ranked by severity. **B** = blocker, **I** = important, **N** = nit. Paths are under
`core/`. Fixes are scheduled in section 6 (the item number is cited there).

### Blockers
- **B1** `tests/internal/testsupport/repositories.go:53-55` — `v1.Repositories` has no `Tags`,
  `TagRules`, `TagAssignments` fields, so `go build ./...` and `go vet ./...` fail and **every
  test package that imports testsupport fails to build** (verified: application, persistence,
  presentation packages all `[build failed]`). Fix: add the three ports to
  `internal/presentation/api/v1/build_deps.go` `Repositories` and wire the GORM repositories
  in `cmd/api/main.go`. First step of section 6.
- **B2** `internal/infrastructure/persistence/tag_rule_repository.go:37` and
  `tag_assignment_repository.go:24` — `shareColumns` is embedded **anonymously with an
  unexported type name**. GORM v1.31.2 skips non-exported field names
  (`schema/schema.go:221`, `ast.IsExported(fieldStruct.Name)`), so `share_bps` and
  `share_amount_cents` are never written nor read: **every share is silently lost**.
  Fix: a named embedded field like `recurrenceColumns`
  (`income_repository.go:22`): `Share shareColumns \`gorm:"embedded"\``, and use
  `m.Share.ShareBps` in the `Updates` maps. `TestModelsMatchSchema` catches it
  ("columns without a model field").
- **B3** All WIP code has no tests (directive 3). Section 6, steps 1–4 back-fill them before
  any new code builds on it.

### Important
- **I1** `internal/domain/service/tagging.go:33-38` and `:139-159` — shares are summed after
  rounding each percent to cents, which refuses valid splits (50% + 50% of R$ 0.05 = 6 cents)
  and is inconsistent at the boundary. Fix per ADR 0020: one unexported helper
  `fitsAmount(fixedCents, bps, amount)` with `Σfixed×10000 + Σbps×amount ≤ amount×10000`
  (no-share person = 10000 bps), used by both `ValidateAssignments` and `ReconcileRuleTags`.
- **I2** `internal/domain/entity/tag_rule.go:164` — `validate` checks `AppliesTo` with
  `ParseRuleTarget`, which accepts `""` (as ANY). `Change(TagRuleDetails{AppliesTo: &""})`
  therefore stores `""`, the DB CHECK rejects it and the client gets a 500. Fix: validate
  against the four constants only; the application parses input with `ParseRuleTarget`.
- **I3** `internal/domain/repository/tag_assignment.go:39` (`CountShares`) only covers
  assignments. A person tag turned normal while a rule action gives it with a share leaves an
  invalid rule (`ValidateRuleActions` would now fail on it). Fix in `UpdateTag`: also refuse
  (409) when `ITagRuleRepository.ListByTag` returns a rule whose action for the tag has a
  share. No new repository method.
- **I4** `internal/application/tagging/tagger.go:27-30` — `TagNew` lists enabled rules, tags,
  assignments and dismissals per item; confirming an invoice of N rows costs ~4N queries.
  Fix: callers with several items (confirm) use one `Refresh(items)` (D9).
- **I5** RULE assignments survive their rule's deletion
  (`tag_rule_repository.go:191-198`, `:210-220`) with a dangling `ruleId`; the intended
  behaviour is now decided → **Q1 (c)**: convert them to MANUAL.
- **I6** `internal/application/card/delete_card.go` has no `Tx` and no rule cascade; needed by
  D11 (not WIP code, but the WIP repo method `DeleteByCard` is unused until then).

### Nits
- **N1** `tagger.go:41` — `rules == nil` as "load the enabled rules" is ambiguous (a caller's
  empty-but-nil slice reloads everything). Split into `Refresh(ctx, userID, items)` and an
  unexported/explicit `RefreshWith(…, rules)` used by apply.
- **N2** `tagger.go:47` — `Refresh` assumes all items have the kind of `items[0]`; return an
  error on mixed kinds instead of writing to the wrong column.
- **N3** `tagging/item.go:28,37` — "the latest one, ideally": make it the contract ("must be
  the latest segment") and have the modules pick it (`ListBySeries`, last element).
- **N4** `tag_assignment_repository.go:126-129` — one `UPDATE` per assignment to clear
  dismissals, and `:152-153` a second statement to set `dismissed`; both use `UpdateColumn`,
  which skips the audit callbacks. Prefer setting `dismissed` in the same `UPDATE` as the soft
  delete (a `SoftDelete` variant taking extra columns) and clearing dismissals with one
  `UPDATE` per kind.
- **N5** `migrations/00007_create_tags.sql:113` — `tag_assignments_dismissed_idx (user_id,
  tag_id) WHERE dismissed` serves no query (`ListDismissed` filters by the item column). Drop
  it. The migration is uncommitted, so it can still be edited; a dev DB that already ran it
  needs `goose down` once (say so in the report).
- **N6** `tests/internal/testsupport/tags.go:193,200` — the fake's duplicate check and
  dismissal clearing ignore `UserID`; scope them like the real repository.
- **N7** `internal/domain/service/tagging.go:69-79` — `EvaluateRules` sorts the rules on every
  call; `apply` calls it once per item. Fine at this scale; optionally sort once in `Refresh`.
- **N8** Tag name uniqueness relies on Postgres `lower()` matching Go's `strings.EqualFold` in
  the fake; holds with the `postgres:17` default UTF-8 locale. Cover it with an accented-name
  persistence test.
- **N9** `share.go` — a percent `"50"` comes back as `"50.00"`; document it in `ShareDTO`.

Fine as written: `NormalizeText` moved out of `reconcile.go` (the reconcile tests still pass),
the migration's CHECKs (one item column, one share, RULE ⇔ `rule_id`, dismissed ⇒ deleted),
partial unique indexes, `itemsWithTags` (`EXISTS`-free `IN (… GROUP BY … HAVING COUNT(DISTINCT))`
keeps the page count correct), user scoping in every repository method, `TagRule.Before`
(UUIDv7 = age).

## 4. Domain and API contract

### Domain (exists; changes in bold)
- `valueobject`: `NormalizeText`, `Share` (`PercentShare`, `AmountShare`, `ParseShare`,
  `ShareOf`, `SameShare`), `TaggedKind`, `TagSource`, `RuleTarget`, `TagMatch`,
  `DescriptionCondition`.
- `entity`: `Tag` (`NewTag`, `Change`), `TagAssignment`, `TagRule` (`NewTagRule`, `Change`,
  `RemoveTag`, `Matches`, `Before`; **I2**), `RuleSubject`.
- `service/tagging.go`: `ValidateAssignments` (**I1**, **D5 `MaxItemTags`**),
  `ValidateRuleActions`, `EvaluateRules`, `ReconcileRuleTags` (**I1**).
- `service`: **`InvoiceRowAmount(line) Money`** — the total the new expense gets (`row × N`
  for `k/N`), extracted from `ExpenseFromInvoiceRow` so the preview (D8) and the confirm use
  the same number.
- Repository ports: `ITagRepository`, `ITagRuleRepository`, `ITagAssignmentRepository` (D12, incl. `DetachRules`),
  `ExpenseFilter.Tags`. **`IIncomeRepository` / `IRecurringExpenseRepository` need no new
  method**: the series filter uses `ItemsWithTags` and filters the series in memory.

### Application
**`application/tagging`** (ADR 0019): `Tagger{Tags, Rules, Assignments}` with `TagNew`,
`Refresh` (N1), `Suggest`, `Load`, `LoadOne`, `Set`, `Remove`; `Item` + `ExpenseItem`,
`IncomeItem`, `RecurringExpenseItem`; `ParseFilter`, `ParseShare`, `ToShareDTO`, `ParseTagID`.

**`application/tag/`** — `doc.go`, `tag_mapper.go`, one use case per file:
| File | Use case | Notes |
|---|---|---|
| `create_tag.go` | `CreateTag` | 409 on duplicate name |
| `list_tags.go` | `ListTags` | paged, by name; `?person=true\|false` (other → 422) |
| `get_tag.go` | `GetTag` | 404 for unknown/other user's |
| `update_tag.go` | `UpdateTag` | partial; 409 on duplicate name; 409 on person→normal with shares (assignments or rule actions, **I3**) |
| `delete_tag.go` | `DeleteTag` | one Tx: `Assignments.DeleteByTag`, then for each `Rules.ListByTag`: `RemoveTag` + `Update`, then `Tags.SoftDelete` |

DTOs in `tag/dto/`: `tag_dto.go` (`TagDTO{id, name, color?, isPerson}` `@name Tag`),
`create_tag_request_dto.go` (`{name required, color?, isPerson?}`),
`update_tag_request_dto.go` (`{ID -, name?, color?, isPerson?}`; `color: ""` clears it),
`list_tags_request_dto.go` (`{person form, PageRequestDTO}`).

**`application/tagrule/`** — `doc.go`, `tag_rule_mapper.go`, `rule_input.go` (shared parsing:
conditions → `RuleConditions` with account/card ownership checks and D6; actions →
`[]RuleAction` with `ValidateRuleActions`), and:
| File | Use case | Notes |
|---|---|---|
| `create_tag_rule.go` | `CreateTagRule` | defaults: `enabled: true`, `appliesTo: ANY`, `priority: 0` |
| `list_tag_rules.go` | `ListTagRules` | paged, by priority then age |
| `get_tag_rule.go` | `GetTagRule` | 404 |
| `update_tag_rule.go` | `UpdateTagRule` | partial; `conditions` and `actions` replace the whole value when present |
| `delete_tag_rule.go` | `DeleteTagRule` | Tx: `Rules.SoftDelete`, then `Assignments.DetachRules` (Q1) |
| `apply_tag_rules.go` | `ApplyTagRules` | D7; one `Tagger.Refresh` per kind with rules listed once |

DTOs in `tagrule/dto/`: `tag_rule_dto.go` (`{id, name, priority, enabled, appliesTo,
conditions, actions: []TagRef}` `@name TagRule`), `rule_conditions_dto.go`
(`{bankAccountId?, cardId?, description?}` `@name RuleConditions`),
`description_condition_dto.go` (`{op: CONTAINS|STARTS_WITH|EQUALS, value}`
`@name DescriptionCondition`), `create_tag_rule_request_dto.go`,
`update_tag_rule_request_dto.go`, `list_tag_rules_request_dto.go`,
`apply_tag_rules_request_dto.go` (`{from?, to?}`), `apply_tag_rules_response_dto.go`
(`{added, updated, removed}`). Rule actions reuse `appdto.TagRefDTO`.

**Item modules**
- `expense`: `ExpenseDTO.tags`; `ListExpensesRequestDTO` embeds `appdto.TagFilterRequestDTO`
  → `ExpenseFilter.Tags`; `CreateExpense` → `Tagger.TagNew` in its Tx; `DeleteExpense` →
  `Tagger.Remove`; `GetExpense`/`ListExpenses` → `Tagger.Load`; new `set_expense_tags.go`
  (`SetExpenseTags`, request `appdto.SetItemTagsRequestDTO`, response `ExpenseDTO`).
- `income`: `IncomeDTO.tags`, `IncomeOccurrenceDTO.tags` (series tags); list filter
  (`ItemsWithTags(TaggedIncome)` → keep incomes whose `SeriesID` matches, before expanding);
  `CreateIncome` → `TagNew(IncomeItem)`; `DeleteIncome` (whole series) → `Remove(SeriesID)`;
  `Update`/`Stop` never run the rules (D10); an amount change re-validates the series' shares
  (Q3, 422); get/series/list load tags; new
  `set_income_tags.go` (`SetIncomeTags`, `:id` = any segment, item = latest segment).
- `recurringexpense`: same as income with `TaggedRecurringExpense`,
  `set_recurring_expense_tags.go`.
- `invoiceimport`: `InvoiceRowDTO.suggestedTags []ItemTagDTO` (omitempty, D8) filled by
  `GetInvoiceImport` (gains `Accounts`, `Tagger`); new `dto/confirm_invoice_row_dto.go`
  (`{position int, tags *[]TagRefDTO}` `@name ConfirmInvoiceRow`) and
  `ConfirmInvoiceImportRequestDTO.Rows []ConfirmInvoiceRowDTO`; `ConfirmInvoiceImport` gains
  `Tagger` and applies D9.
- `bankaccount.DeleteBankAccount` → `TagRules.DeleteByBankAccount`; `card.DeleteCard` gains
  `Tx`, `TagRules`, `Assignments` → `DeleteByCard` (D11), then `DetachRules` on the returned
  rule IDs (Q1); `DeleteBankAccount` likewise.

### HTTP (all under `/api/v1`, bearer auth, envelope; listings paginated)
| Method | Path | Body | Success | Errors |
|---|---|---|---|---|
| POST | `/tags` | `CreateTagRequest` | 201 `Tag` | 422, 409 name |
| GET | `/tags` | `?person=&page=&pageSize=` | 200 `Page<Tag>` | 422 |
| GET | `/tags/:id` | — | 200 `Tag` | 404 |
| PATCH | `/tags/:id` | `UpdateTagRequest` | 200 `Tag` | 404, 422, 409 name / shares |
| DELETE | `/tags/:id` | — | 204 | 404 |
| PUT | `/expenses/:id/tags` | `SetItemTagsRequest` | 200 `Expense` | 404, 422 |
| PUT | `/incomes/:id/tags` | `SetItemTagsRequest` | 200 `Income` | 404, 422 (shares on incomes) |
| PUT | `/recurring-expenses/:id/tags` | `SetItemTagsRequest` | 200 `RecurringExpense` | 404, 422 |
| POST | `/tag-rules` | `CreateTagRuleRequest` | 201 `TagRule` | 422 |
| GET | `/tag-rules` | `?page=&pageSize=` | 200 `Page<TagRule>` | 422 |
| GET | `/tag-rules/:id` | — | 200 `TagRule` | 404 |
| PATCH | `/tag-rules/:id` | `UpdateTagRuleRequest` | 200 `TagRule` | 404, 422 |
| DELETE | `/tag-rules/:id` | — | 204 | 404 |
| POST | `/tag-rules/apply` | `ApplyTagRulesRequest` | 200 `ApplyTagRulesResponse` | 422 |
| GET | `/expenses`, `/incomes`, `/recurring-expenses` | + `?tags=&tagMatch=` | 200 pages | 422 bad ID / >20 tags / bad mode |
| GET | `/imports/:id` | — | 200 `InvoiceImport` (+`suggestedTags`) | 404 |
| POST | `/imports/:id/confirm` | `{rows: [ConfirmInvoiceRow]}` | 200 `InvoiceImport` | 404, 409, 422 |

Error rules: a malformed **path** ID is 404 (`ParseResourceID`); a malformed or unknown ID in
a **body or query** is 422 (`ParseTagID`), including another user's tag/account/card in a
body; another user's tag in a **filter** matches nothing (200, empty page). `SetItemTags`
with `tags` missing is 422; `[]` clears the item's tags.

## 5. Work split

Back-end developer only (`core/`). The front has no tag work in 4a. Inside the back-end,
after step 0, steps 1–3 (domain, persistence, tagging) are independent of each other once
the domain fixes I1/I2 land; steps 4 (`tag/`) and 5 (`tagrule/`) are independent of step 6
(item modules); steps 7–9 depend on 4–6. Q1–Q5 are resolved, so nothing is blocked.

## 6. Test plan (TDD), in build order

Tests mirror `internal/` under `core/tests/` (one test file per source file, black-box
package `<pkg>_test`). Each bullet is a test case to write **first**; where it exposes a WIP
bug, the fix follows in the same step.

### Step 0 — unblock the build (B1)
- Add `Tags`, `TagRules`, `TagAssignments` to `v1.Repositories`; wire the GORM repos in
  `cmd/api/main.go`. `go build ./... && go vet ./... && go test -short ./...` green (no
  behaviour change yet).

### Step 1 — domain, existing code (`tests/internal/domain/…`)
- `valueobject/text_test.go`: `NormalizeText` folds case, accents (á, ç, ñ…), drops spaces
  and punctuation (`"DL *UberRides"`, `"dl*uberrides"`, `"DL Uber Rides"` equal); keeps
  digits; empty → empty.
- `valueobject/share_test.go`: `PercentShare` bounds (0, 1, 10000, 10001); `AmountShare`
  zero/negative refused; `ParseShare`: `"50"`→5000, `"33.33"`→3333, `"0.01"`→1, `"100"`,
  `"100.01"`/`"0"`/`"-5"`/`"1.234"`/`"abc"` → 422, both given → 422, neither → nil; amount
  `"40.00"`, `"0"` → 422; `ShareOf` nil/amount/percent rounding (half up); `Percent()`
  formats `"50.00"`; `Equal`/`SameShare` (percent vs amount, nil vs nil, nil vs set).
- `valueobject/tagged_kind_test.go`: `IsExpense`; `ParseRuleTarget` ("" → ANY, the four
  values, others 422); `Includes` (ANY includes all, each kind only itself);
  `ParseTagMatch` ("" → any, any, all, other 422).
- `valueobject/description_condition_test.go`: valid ops; bad op 422; value trimmed; >100
  chars 422; only punctuation 422; `Matches` for CONTAINS/STARTS_WITH/EQUALS ignoring case,
  accents, spaces (`contains "uber"` matches `"DL *UberRides"`).
- `entity/tag_test.go`: `NewTag` trims and collapses spaces, empty name 422, 50/51 runes,
  color `#A1B2C3` lowered, bad color 422, empty color ok, fresh ID; `Change` keeps the tag
  intact when invalid; nil fields kept.
- `entity/tag_assignment_test.go`: `NewTagAssignment` sets all fields and a fresh ID.
- `entity/tag_rule_test.go`: defaults (enabled, ANY); name required/100 runes; negative
  priority 422; no condition 422; card without account 422; enabled with no actions 422;
  disabled with no actions ok; >20 actions 422; duplicate tag 422; **`AppliesTo: ""` via
  `Change` → 422 (I2, fails today)**; `Change` atomic; `RemoveTag` drops the action, keeps
  others, disables when empty; `Matches` (disabled, AppliesTo, account mismatch / missing,
  card, description, all AND-ed); `Before` (priority, then older ID).
- `service/tagging_test.go`:
  - `ValidateAssignments`: unknown tag 422; duplicate 422; share on non-person 422; share on
    income 422; person without share = whole amount; two shareless persons 422; percent +
    amount mixed within the amount ok; amount above total 422; **50% + 50% of R$ 0.05 ok
    and 50% + 50.01% refused (I1, fails today)**; non-person tags don't count; **21 tags
    422 (D5)**.
  - `ValidateRuleActions`: unknown tag 422; share on non-person 422.
  - `EvaluateRules`: matching ignores accents/case/spaces; card AND description; priority
    wins on the same tag; tie → older rule; `AppliesTo`; disabled rule ignored; incomes get
    no shares; result in rule order.
  - `ReconcileRuleTags`: adds missing; updates a changed share; updates a changed rule ID;
    removes rule tags no rule gives; never touches manual tags; manual wins over a wanted
    rule tag; dismissed not re-added; overflow skipped with the higher-priority rule kept,
    counting manual shares first (ADR 0020); incomes (`Amount` nil) never skip; exact
    arithmetic boundary (I1).
- Fixes in this step: I1, I2, D5.
- Existing `service/reconcile_test.go` must stay green untouched.

### Step 2 — persistence (`tests/internal/infrastructure/persistence/…`, need `TEST_DATABASE_URL`)
- `migrate_test.go` — **no edit**: `TestModelsMatchSchema` already iterates `Models()` and
  must fail on B2 first, then pass after the fix.
- `tag_repository_test.go`: create/find; audit columns (`created_by`) via raw SQL; duplicate
  name ignoring case → `ErrConflict`, including accented names (`"Ágata"` vs `"ágata"`, N8);
  name reusable after soft delete; another user's tag → `ErrNotFound`; `FindByIDs` skips
  unknown and other users' IDs; `ListByUser` paged by name, `IsPerson` filter, total;
  `Update` conflict and 404; `SoftDelete` sets `deleted_by`.
- `tag_rule_repository_test.go`: round trip of every field incl. description and **action
  shares (B2)** and action order; `ListByUser` by priority then age, paged; `ListEnabled`;
  `ListByTag` (live actions only); `Update` replaces actions (old rows soft-deleted, a tag
  can be re-added); `SoftDelete` deletes the actions; `DeleteByBankAccount` /
  `DeleteByCard` (only matching rules, user-scoped); CHECKs via raw SQL insert: no
  condition, card without account, partial description, `applies_to ''`, two shares on an
  action, `share_bps` 0/10001.
- `tag_assignment_repository_test.go`: round trip for each kind with **shares (B2)**;
  `ListByItems` user- and kind-scoped; `Create` duplicate (item, tag) → `ErrConflict`;
  `Remove(dismiss=false)` vs `(true)`; `ListDismissed`; `Create` again clears the dismissal;
  `Update` source/rule/share; `DeleteByItems`; `DeleteByTag`; `ItemsWithTags` any/all,
  duplicate IDs in `all`, other user's tags match nothing, soft-deleted assignments
  ignored; `CountShares`; the same calls inside `TxManager.WithinTx` see uncommitted rows
  (checks the `NewDB` sessions keep the transaction); CHECKs via raw SQL: zero/two item
  columns, two shares, RULE without `rule_id`, MANUAL with `rule_id`, dismissed while live.
- `expense_repository_test.go` (**add** cases only): `ListByUser` with `Tags` any/all
  combined with date/account filters, `Total` equal to the filtered count across pages.
- Fixes in this step: B2, N4, N5.
- `helpers_test.go` needs no change: `TRUNCATE users … CASCADE` also empties the new tables
  (they reference `users`); a test that leaves tags behind proves it.

### Step 3 — fakes (`tests/internal/testsupport/tags.go`)
- Fix N6. Add `tests/internal/testsupport/tags_test.go` only for the logic that must match
  the real repository: `ItemsWithTags` any/all, dismissal set/cleared, unique name ignoring
  case. (Application tests in steps 4–8 exercise the rest.)
- Add a `NewTagger(r *Repositories) tagging.Tagger` helper next to `NewRepositories`.

### Step 4 — `application/tagging` (`tests/internal/application/tagging/…`)
- `filter_test.go`: empty → nil; bad `tagMatch` 422 (even without tags); malformed ID 422;
  21 IDs 422; spaces trimmed; `all` kept.
- `share_mapper_test.go`: `ParseShare` nil/percent/amount/both; `ToShareDTO` round trip;
  `ParseTagID` malformed → 422 (not 404).
- `item_test.go`: `ExpenseItem`/`IncomeItem`/`RecurringExpenseItem` map ID (series ID for
  series), amount and subject.
- `tagger_test.go`:
  - `TagNew`: matching rule tags the item as RULE with `ruleId` and share; non-matching rule
    doesn't; disabled rule doesn't.
  - `Refresh`: counts added/updated/removed; manual kept; dismissed skipped; overflow skipped;
    mixed kinds → error (N2); explicit rules vs loaded (N1).
  - `Suggest`: returns per-item DTOs, saves nothing.
  - `Load`/`LoadOne`: every ID gets a list (empty when none), sorted by name, deleted tag left
    out, user-scoped.
  - `Set`: adds manual; changes a share (rule → manual); keeps a listed rule tag as RULE;
    removed rule tag is dismissed and a later `Refresh` doesn't bring it back; re-adding it
    manually works; a removed MANUAL tag is dismissed too and `Refresh` with a rule giving it
    doesn't add it back (Q2); validation failure saves nothing;
    another user's tag ID 422.
  - `Remove`: deletes the item's assignments only.
- Fixes: I4 (batch API), N1, N2, N3.

### Step 5 — `application/tag` (`tests/internal/application/tag/…`, `helpers_test.go` new)
- `create_tag_test.go`: created, 409 duplicate (case), 422 invalid, 401 without actor.
- `list_tags_test.go`: by name, paged, `person` filter, bad `person` 422, only own tags.
- `get_tag_test.go`: own 200, other user's 404, malformed ID 404.
- `update_tag_test.go`: rename, clear color, 409 duplicate, person→normal 409 with an
  assignment share **and with a rule action share (I3)**, ok without shares, 404.
- `delete_tag_test.go`: assignments of every kind removed, rule actions removed, a rule left
  empty is disabled, a rule with other actions stays enabled, 404 for another user's.

### Step 6 — `application/tagrule` (`tests/internal/application/tagrule/…`)
- `create_tag_rule_test.go`: defaults; description normalized; `cardId` alone fills the
  account (D6); card of another account 422; another user's account/card/tag 422; share on
  non-person 422; no condition 422.
- `list_tag_rules_test.go`: by priority then age, paged, own only.
- `get_tag_rule_test.go`, `update_tag_rule_test.go` (partial, actions replaced, re-validated,
  404), `delete_tag_rule_test.go` (404; its RULE tags become MANUAL with no `ruleId`, other
  rules' tags untouched, and a later apply keeps them — Q1).
- `apply_tag_rules_test.go`: a rule created after the items tags them; counts; range limits
  expenses by date and series by activity; no range = everything; dismissed tag not
  re-added; manual untouched; a rule disabled since → its tags removed; overflow skipped;
  another user's items untouched.

### Step 7 — item modules (`tests/internal/application/{expense,income,recurringexpense}/…`)
Existing fixtures get the `Tagger` field (Q5, mechanical). New tests in the existing files
(adding is allowed) or new files:
- `create_expense_test.go`: a matching rule tags the new expense; no rule → `tags: []`.
- `delete_expense_test.go`: tags removed with the expense.
- `get_expense_test.go`, `list_expenses_test.go`: tags loaded; filter `any`/`all`; bad
  filter 422; another user's tag → empty page.
- `set_expense_tags_test.go` (new): replace, shares, 422 overflow, 404 other user's expense,
  dismissal.
- Income and recurring expense, same list (`create_*`, `delete_*`, `get_*`, `get_*_series`,
  `list_*`, `set_*_tags`), plus: **a series split (update from date D / stop) keeps its
  tags and doesn't run the rules (D10)**; shares on an income 422; recurring share checked
  against the latest segment; occurrences carry the series' tags; **updating a recurring
  expense's amount below its fixed person shares is a 422 and nothing changes (Q3)**, an
  amount that still fits is accepted.

### Step 8 — cascades and invoice import
- `bankaccount/delete_bank_account_test.go`, `card/delete_card_test.go` (add): rules with a
  condition on the account/card are deleted; other rules kept; the deleted rules' tags become
  MANUAL (Q1).
- Persistence (add to step 2's files): `tag_assignment_repository_test.go` — `DetachRules`
  converts only the given rules' live RULE rows, user-scoped, and satisfies the
  `tag_assignments_rule_source` CHECK; `tag_rule_repository_test.go` —
  `DeleteByBankAccount`/`DeleteByCard` return the deleted IDs.
- `service/invoice_expense_test.go` (add): `InvoiceRowAmount` single and `k/N`.
- `invoiceimport/get_invoice_import_test.go` (add): suggested tags on MISSING and
  UNKNOWN_CARD rows only, while CONCLUDED only; an unknown card matches only rules without
  a card condition; a rule created after the upload shows up; nothing stored.
- `invoiceimport/confirm_invoice_import_test.go` (Q5 helper edit, then add): rows without
  `tags` get the rule tags; rows with `tags` get exactly those as MANUAL; `tags: []` → none;
  invalid tags → 422 and **nothing** confirmed (import still CONCLUDED, no expense); rules
  listed once for the batch (assert via a counting fake or by behaviour).

### Step 9 — presentation (`tests/internal/presentation/…`)
- `docs/v1`: `tag_controller.go`, `tag_rule_controller.go` (interfaces + annotations);
  `SetTags` on the expense/income/recurring expense interfaces; `@Param tags`/`tagMatch` on
  the three listings; confirm body. Regenerate: `go generate ./internal/presentation/docs/...`.
  `doc_test.go` (`TestOpenAPIMatchesRoutes`) must pass untouched.
- `api/v1`: `tag_controller.go`, `tag_rule_controller.go`, routes, `BuildDeps` wiring (the
  `Tagger` built once and shared).
- `api/v1/tag_controller_test.go`, `tag_rule_controller_test.go` (new): every route, envelope,
  pages (`totalItems`, `totalPages`), 201/204, 404 for another user's, 409, 422.
- `expense_controller_test.go`, `income_controller_test.go`,
  `recurring_expense_controller_test.go` (add): `PUT …/tags`, `tags` in responses, filter and
  bad filter 422.
- `invoice_import_controller_test.go`: Q5 edits at `:155`/`:159`, then add `suggestedTags`
  and confirm with `tags`.

### Step 10 — docs
- `CLAUDE.md` (back-end developer, directive 6): a "Tags" bullet under core architecture
  (tagging package, dismissal, share rule, filter, when rules run), the new fakes and
  `NewTagger` in the testsupport line.

## 7. Verification

From `core/`, with Postgres up (`docker compose up -d postgres` from the root) and
`TEST_DATABASE_URL` set:
```bash
go build ./... && go vet ./...
go generate ./internal/presentation/docs/... && git status --short internal/presentation/docs   # spec updated
go test -race -p 1 ./...                         # full suite incl. persistence
go test -coverpkg=./internal/... ./... | tail    # coverage of the new packages
```
The report lists pass/fail counts per package and every edit to an existing test file
(expected: only the Q5 ones).

## 8. Smoke test (real server, prints statuses and counts only)

Run against `go run ./cmd/api` with a fresh user; `jq` extracts only IDs, statuses and
counts. **Never print a statement's rows, descriptions or amounts** (directive 5).
1. Register/login; create a bank account and its card; `POST /tags {"name":"Luiza","isPerson":true}` → 201.
2. `POST /tag-rules` "card X + contains `<merchant>` → Luiza 100%" → 201.
3. Upload a real invoice for that account; wait for CONCLUDED via `GET /imports/:id`; print
   `summary` and the **count** of rows with non-empty `suggestedTags`.
4. Confirm the MISSING rows without `tags`; print the count of `GET /expenses?tags=<luiza>`.
5. Create a second rule (another merchant) and `POST /tag-rules/apply` → print
   `{added, updated, removed}`; added > 0.
6. `PUT /expenses/:id/tags {"tags":[]}` on one tagged expense; apply again; that expense's
   `tags` length stays 0.
7. `GET /expenses?tags=<a>,<b>&tagMatch=all` → print `totalItems`; `tagMatch=bad` → 422.
8. `DELETE /tags/<luiza>` → 204; the filter count is 0; the first rule is disabled
   (`enabled:false`), print it.
9. `GET /tags?page=1&pageSize=1` → `totalPages` equals the tag count.

## 9. Pass 2 fixes

Tester pass 1 found **no failures**. The user asked for one more short pass before the commit:
some missing tests, a few nits and one behaviour change (decided by the user). Owner of every
item: **backend-developer** (`core/`). Work test-first; regenerate the OpenAPI doc at the end.

### 9.1 Behaviour change (user decision): confirming with `rows: []` is a 422
Today `POST /imports/:id/confirm {"rows":[]}` moves the import to CONFIRMED and adds nothing.
From now on it is a **422** and the import **stays CONCLUDED**. No ADR: it narrows the confirm
input of ADR 0011 without changing the design; it is recorded here and in the API docs.

- **Where:** `ConfirmInvoiceImport.Execute` (application), right after `imp.Confirm(positions)`
  and **before** `Imports.Update`: `len(chosen) == 0` → `domainerr.Validation("choose at least
  one row to add")`. The transaction rolls back, so the status change made in memory by
  `Confirm` is never saved. Keep `entity.InvoiceImport.Confirm` unchanged, so the error order
  stays: unknown/other user's import → 404, not CONCLUDED (queued, already confirmed) → 409,
  empty list → 422. This keeps `tests/internal/domain/entity/invoice_import_test.go:86,99` and
  `tests/internal/infrastructure/persistence/invoice_import_repository_test.go:79-80` (they
  call `Confirm(nil)`) and `confirm_invoice_import_test.go:85,100` valid without edits.
- Missing `rows` stays a 422 with a new message (no more "send [] to add nothing"). Update the
  doc comment of `dto/confirm_invoice_import_request_dto.go` ("at least one row"), the
  `@Description`/`@Failure 422` of the confirm route in `docs/v1/invoice_import_controller.go`,
  and the confirm line of `CLAUDE.md`.
- **New tests first:**
  - `confirm_invoice_import_test.go`: `TestConfirmWithNoRowsIsRefused` — `[]` → ErrValidation,
    `GET` still shows CONCLUDED, no expense, and a later confirm with a valid row succeeds.
  - `invoice_import_controller_test.go`: `{"rows":[]}` → 422 envelope, then `GET /imports/:id`
    status is CONCLUDED.
- **Existing tests that assert the old behaviour — the change is user-approved, so these
  edits are approved by the SE as the matching test changes; list them in the report:**
  1. `tests/internal/application/invoiceimport/confirm_invoice_import_test.go:89-97`
     (`TestConfirmErrors`). Today: confirm `[]` succeeds, then a second confirm `[0]` is a 409,
     then "nothing should be added". New sequence (the assertion on line 89 flips, which **is**
     the behaviour change; the other two assertions keep their meaning):
     - confirm `[]` → **ErrValidation** (was: success);
     - "nothing should be added" (0 expenses) — unchanged assertion, moved right after;
     - confirm one addable position (e.g. `[]int{1}`) → success; a second confirm → **ErrConflict**
       (unchanged assertion). Lines 85 and 100 stay as they are.
  2. `tests/internal/application/invoiceimport/get_invoice_import_test.go:89`
     (`TestGetInvoiceImportSuggestsOnlyOnConcludedImports`): the setup confirms `[]` only to
     reach CONFIRMED. Change the setup to confirm one addable position; the assertions (no
     suggestions once CONFIRMED, none on a queued import) don't change. Mechanical.
  If any **other** existing test breaks, stop and report it — it is not approved.

### 9.2 Missing tests (from the tester)
| # | Test | Status after SE check | Work |
|---|---|---|---|
| T1 | Controller: `suggestedTags` on `GET /imports/:id`, and confirm with `rows:[{position, tags}]` | missing | Add to `tests/internal/presentation/api/v1/invoice_import_controller_test.go`: create a tag and a rule over HTTP, upload/process with the fake parser, `GET` shows `suggestedTags` on the matching addable row only; confirm one row with `tags` (MANUAL, share) and one without (RULE); `GET /expenses` shows them; invalid `tags` → 422 and the import stays CONCLUDED. |
| T2 | Confirm lists the rules once per batch (D9) | **already covered** — `confirm_invoice_import_test.go:105-162` (`countingRules`, asserts `listed == 1`) | None. |
| T3 | `DeleteByBankAccount`/`DeleteByCard` return the deleted IDs | **already covered** — `tag_rule_repository_test.go:201-211` asserts the IDs (card: exactly the one rule; account: both rules, card ones included; other user: empty) | None. |
| T4 | Controller: `?tags=` filter and bad filter on incomes and recurring expenses | missing | Add to `income_controller_test.go` and `recurring_expense_controller_test.go`: two series, one tagged via `PUT …/tags`; `GET` with `tags=<id>` returns only that series' occurrences (`totalItems`); `tagMatch=all` with two tags; malformed tag ID → 422; `tagMatch=bad` → 422. |
| T5 | `tagMatch` is case-sensitive (`ANY` → 422) | domain covered (`tagged_kind_test.go:43`); not pinned at the edges | Add `ANY` → 422 to `tests/internal/application/tagging/filter_test.go` and one HTTP case (`GET /expenses?tags=<id>&tagMatch=ANY` → 422) in `expense_controller_test.go`. |

### 9.3 Nits
- **N-a** `internal/application/tag/update_tag.go:66`: "has a share on 1 items". Use a
  singular/plural form ("on 1 item" / "on N items"); add an assertion on the message only if
  a test already inspects it (don't change existing assertions).
- **N-b** OpenAPI annotations: on the three listings, `tagMatch` → `"any (default) or all,
  lowercase; anything else is a 422"`; on `CreateTagRuleRequestDTO`/`UpdateTagRuleRequestDTO`
  `priority` (field comment / swag description) and the tag-rules `@Description`: "a lower
  number wins when two rules give the same tag; ties go to the older rule". Regenerate.
- **N-c** (review nit 1) `internal/domain/service/tagging.go` `ReconcileRuleTags`: stop
  adding rule tags once the item would have `MaxItemTags` (20) live tags (manual + kept rule
  tags), the same way an overflowing share is skipped. Test first in
  `tests/internal/domain/service/tagging_test.go` (19 manual + 2 wanted → 1 added) and one
  `Refresh` case in `tagger_test.go`. **Worth doing:** otherwise rules can produce an item that
  `PUT …/tags` (sending its current tags) and the Q3 amount check then refuse.
- **N-d** (review nit 2) `update_income.go` / `update_recurring_expense.go` `split`: the share
  check runs on the new segment even when it isn't the series' latest. Keep the behaviour
  (stricter, harmless) and add a one-line comment saying so. No test change.
- **N-e** (review nit 4) `internal/domain/repository/tag_assignment.go` `Create`: document "all
  assignments belong to one user" on the port. Comment only.

### 9.4 Verification
As in section 7 (`gofmt`, build, vet, `go test -race -p 1 ./...` with `TEST_DATABASE_URL`,
`go generate ./internal/presentation/docs/...`). The report lists the two approved test edits
of 9.1 and nothing else changed in existing tests.

Out of scope for this pass: the LGPD gap (Q4); `page=0` clamping and the empty-body 400 on
`POST …/stop` (both older than this phase).

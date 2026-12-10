# Front F2 — bank accounts and cards

- **Status:** Approved (2026-12-10); SE review passed (section 10.4)
- **Date:** 2026-12-10
- **Branch:** `feature/front-accounts-cards`
- **Parent plan:** [nextjs-front.md](nextjs-front.md). This is roadmap row F2; F1 conventions
  (sections 6.1–6.7 there) apply unchanged unless this plan says otherwise.
- **ADRs:** 0009, 0013, 0014, 0017, 0026–0030, 0033. New, Proposed: [0035](../adr/0035-front-paged-lists-and-mutation-policy.md)
  and [0036](../adr/0036-front-mirrors-invoice-competence-for-explanation.md).

## 1. Context

F1 left a shell with only "Início". Every later phase needs bank accounts: credit expenses
(F3), recurring expenses charged to an account (F4), the per-bill projection (F5), and the
invoice import, which uploads **to an account** (F6). F2 adds the screens to manage accounts
and their cards. It also introduces the pieces every later list reuses: a paged list with
pagination, a confirmation dialog, a form dialog, and the "invalidate after a mutation"
policy.

Expected outcome:
- On a phone (360 px) or a desktop, the user can list, create, edit and delete bank accounts.
- From an account's page, the user can list, add, edit and delete its cards.
- The forms explain in plain Portuguese what the closing and due days mean.
- Every screen passes axe in both themes.

**No core change is needed.** The contract already covers everything (section 3.1).

## 2. Decisions

### 2.1 Decided (follow from the ADRs and the F1 conventions)

- **One feature folder, `src/features/accounts/`**, holding banks, bank accounts and cards:
  they are one aggregate from the user's point of view, and cards only exist under an account.
- **Banks:** a fixed reference list (today Inter and Nubank). `GET /banks?pageSize=100` is
  loaded once and cached for the session (`staleTime: Infinity`). It is used for the bank
  select and to show a bank's name from its `bankCode`. More than 100 banks is out of scope:
  the fetch asserts `totalPages === 1`, and anything else is an `UnexpectedResponseError`, so
  growth is noticed.
- **The bank of an account can't change.** Core's PATCH has no `bankCode`, so on the edit
  form the bank is shown as read-only text, not a disabled select.
- **Cards have no `GET /cards/:id`.** The card edit dialog is filled from the card already in
  the account's card list. This needs no core change.
- **Mutations: no optimistic updates** (ADR 0035). Each mutation waits for core and then
  invalidates the affected queries:
  - Core makes the decisions: 409 on duplicate card digits, 409 on deleting an account with
    expenses, 422 on an unknown bank.
  - The lists are tiny, and a rollback would mean announcing an undo to screen readers.
  - The submit button shows a pending state meanwhile.
- **Page state lives in the URL** (`?page=N`, ADR 0035). Back, reload and sharing keep the
  page. An invalid or out-of-range page is corrected with `router.replace`. When the last item
  of the last page is deleted, the list goes back one page.
- **Delete always asks first.** Delete uses a shared `ConfirmDialog` (HeroUI `AlertDialog`,
  role `alertdialog`):
  - Initial focus is on **Cancelar**.
  - The destructive button names the object ("Excluir conta", "Excluir cartão").
  - A server error is shown inside the dialog (role `alert`), and the dialog stays open.
- **After a mutation, focus and announcements:**

  | Action | Then | Announced (polite live region) |
  |---|---|---|
  | Create account | Go to its detail page; the `h1` takes focus (`useRouteFocus`) | "Conta criada." |
  | Edit account | Back to the detail page | "Conta atualizada." |
  | Delete account | Go to the list | "Conta excluída." |
  | Add or edit card | Dialog closes; focus returns to the button that opened it | "Cartão adicionado." / "Cartão atualizado." |
  | Delete card | Focus goes to the "Cartões" heading (`tabIndex=-1`), since the row is gone | "Cartão excluído." |

- **Form widgets:**
  - Days use the existing `FormTextField` with `inputMode="numeric"`, the
    `pattern="[0-9]*"` attribute and `autoComplete="off"`. The schema turns the string into an
    integer. There is no spinbutton: steppers are fiddly on phones and add two small targets.
  - Last digits use the same field with `inputMode="numeric"`, `maxLength={4}` and
    `autoComplete="off"`.
  - Bank is a HeroUI `Select` with a visible label.
  - Nickname is optional, with "(opcional)" in the label. Core trims it; sending `""` clears
    it.
- **What PATCH sends:** the edit forms send every editable field, not only the changed ones.
  The form is the whole state, so there is no dirty-tracking bug to have.
- **422 errors** follow decision Q9: the generic `errors.validation` message as a root error.
  The client schema catches every rule core checks, so a 422 means client and server have
  drifted.

### 2.2 Open questions for the user

| # | Question | Options | Recommendation |
|---|---|---|---|
| Q1 | URL language | (a) English `/accounts…`, as F1's `/login`, `/register`; (b) Portuguese `/contas…` | **(a)**. It is consistent with F1, the visible text is already Portuguese, and routes stay aligned with the code. |
| Q2 | Where "Contas" sits in the navigation | (a) In the bottom bar and sidebar now; from F3 on, it moves to "Mais" on phones (the bar becomes Início, Despesas, Recorrentes, Importar, Mais) and stays in the sidebar; (b) always in the bottom bar | **(a)**. Accounts are set up once and rarely touched; the bar is for daily use. The F6 invoice upload can also start from the account page. |
| Q3 | Pagination style, used by every list from now on | (a) "Anterior / Página X de Y / Próxima", page in the URL; (b) a "Carregar mais" button (infinite list) | **(a)**, recorded in ADR 0035. It survives back and reload and is simple for screen readers. (b) suits long feeds and can be revisited for expenses in F3. |
| Q4 | Explaining closing vs due day | (a) Fixed help text plus a live example computed from the typed days ("Uma compra feita hoje entra na fatura que fecha em 25/12 e vence em 05/01/2027"); (b) fixed help text only | **(a)**, recorded in ADR 0036. It mirrors core's rule in the front, for display only, with core's own test cases copied. |
| Q5 | Card create and edit | (a) A dialog on the account page; (b) separate pages | **(a)**. Two fields don't justify a page. The dialog is full-screen on phones, keeps the context, and focus returns to the button that opened it. |
| Q6 | **Approval to change an existing test**: `e2e/shell/theme.spec.ts`, the §12.2 nits (section 7.3) | Approve / don't | **Approve.** The changes make the test stricter (it measures the clickable label; a colour-parse failure becomes explicit) and touch no business rule. The directives still require the user's approval. |

### 2.3 Questions — resolved (user, 2026-12-10)
All six answered with the recommendation: Q1 English URLs (`/accounts…`); Q2 "Contas" in the bar and sidebar now, moving to "Mais" on phones from F3; Q3 "Anterior / Página X de Y / Próxima" with the page in the URL (ADR 0035); Q4 help text plus the live example (ADR 0036); Q5 card create/edit as a dialog; Q6 the N1–N4 edits to the existing `e2e/shell/theme.spec.ts` are **approved** (stricter, intent unchanged). The plan is approved; ADRs 0035 and 0036 are Accepted.

## 3. Domain and API contract

### 3.1 Core routes used (all existing; through `/bff/core/*`)

| Route | Request | Success | Errors the UI handles |
|---|---|---|---|
| `GET /banks?page&pageSize` | — | 200 `Page<Bank{code,name}>` | — |
| `GET /bank-accounts?page&pageSize` | — | 200 `Page<BankAccount>`, ordered by creation | — |
| `POST /bank-accounts` | `{bankCode, nickname?, closingDay, dueDay}` | 201 `BankAccount` | 422 (unknown bank, bad days) |
| `GET /bank-accounts/:id` | — | 200 `BankAccount` | 404 (unknown, malformed or another user's account) |
| `PATCH /bank-accounts/:id` | `{nickname?, closingDay?, dueDay?}` | 200 `BankAccount` | 404, 422 |
| `DELETE /bank-accounts/:id` | — | 204; also deletes its cards and the tag rules that use it or its cards (their tags stay, as manual) | 404; **409 when the account has expenses or recurring expenses** |
| `GET /bank-accounts/:id/cards?page&pageSize` | — | 200 `Page<Card>`, ordered by last digits | 404 |
| `POST /bank-accounts/:id/cards` | `{lastDigits, nickname?}` | 201 `Card` | 404, **409 when the account already has a live card with those digits**, 422 |
| `PATCH /cards/:id` | `{lastDigits?, nickname?}` | 200 `Card` | 404, 409, 422 |
| `DELETE /cards/:id` | — | 204; expenses keep pointing at the card; the tag rules that use it are deleted; its digits can be reused | 404 |

`BankAccount = {id, bankCode, nickname, closingDay, dueDay}` and
`Card = {id, bankAccountId, lastDigits, nickname}`. Every response uses the envelope, and
every listing has the page fields. Common errors (401, 429, 502/503, network) follow F1's
mapping.

### 3.2 Front domain (`src/features/accounts/domain/`)

- **Entities** (plain readonly types):
  - `Bank {code, name}`.
  - `BankAccount {id, bankCode, nickname: string | null, closingDay, dueDay}`. An empty
    nickname maps to `null`.
  - `Card {id, bankAccountId, lastDigits, nickname: string | null}`.
  - `displayName(account, banks)` returns the nickname, or else the bank name, or else the
    code.
- **Rules, mirroring core:**

  | Field | Rule | Message key |
  |---|---|---|
  | `bankCode` | Required (create only) | `validation.required` |
  | `nickname` | Trimmed; at most 60 **code points**; empty means none | `validation.nickname.tooLong` |
  | `closingDay`, `dueDay` | Trimmed text, digits only, integer 1–31 | `validation.required` / `validation.day.range` |
  | `lastDigits` | Trimmed; exactly 4 ASCII digits | `validation.required` / `validation.lastDigits` |

  - A due day ≤ closing day is valid: the bill is then due the month after it closes.
  - Uniqueness of the card digits per account is checked by core only (409 → field error). It
    isn't checked on the client, because the list may be paged.
- **Schemas** (`domain/validation/`):
  - `bank-account.schema.ts` exports `createBankAccountSchema` and `updateBankAccountSchema`.
    The update schema has no `bankCode`.
  - `card.schema.ts` exports `cardSchema`, used for both create and update.
  - Each schema's parsed output is the use case input (ADR 0033).
- **Bill rule** (`domain/services/bill-schedule.ts`, ADR 0036). It is pure and works on
  `CalendarDate` and `YearMonth` strings.
  - `invoiceCompetence(purchase, closingDay, dueDay): YearMonth` is a line-by-line port of
    `entity.BankAccount.InvoiceCompetence`: the closing day is clamped to short months, a
    purchase on or after it goes to the next bill, and a due day ≤ closing day adds one more
    month.
  - `billFor(purchase, closingDay, dueDay)` returns `{competence, closesOn, dueOn}`:
    - `closesOn` is the first clamped closing date **after** the purchase date.
    - `dueOn` is the due day (clamped) in the competence month.
  - The form uses it with `today(now, 'America/Sao_Paulo')`.

### 3.3 Messages (`messages/pt-BR.json`, new `accounts.*` namespace — the exact wording is the developer's)

- **Titles and actions:** "Contas e cartões" (the list `h1`, and "Contas" in the nav), "Nova
  conta", "Editar conta", "Excluir conta", "Adicionar cartão", "Editar cartão", "Excluir
  cartão".
- **Field labels:** "Banco", "Apelido (opcional)", "Dia de fechamento", "Dia de vencimento",
  "Últimos 4 dígitos".
- **Help text for the days:**
  - "Compras feitas a partir do dia de fechamento entram na fatura seguinte."
  - "O vencimento é o dia em que a fatura é paga."
  - "Em meses mais curtos, vale o último dia do mês."
- **Live example (Q4):** "Uma compra feita hoje ({today}) entra na fatura que fecha em
  {closesOn} e vence em {dueOn}." Dates use `formatDate`; the accessible version uses
  `formatDateLong`.
- **Edit hint:** "Mudar os dias vale para novas compras e para as despesas recorrentes desta
  conta; parcelas já lançadas continuam nas suas faturas." This is what core does
  (`update_bank_account.go:15`; recurring bills are computed on read).
- **List items:**
  - Account: "{name}", with "Fecha dia {closing} · Vence dia {due}" and the bank name when a
    nickname is shown.
  - Card: "Final {digits}" plus the nickname.
- **Empty states:**
  - No accounts: "Você ainda não tem contas. Cadastre a conta do seu cartão de crédito para
    lançar compras e importar faturas."
  - No cards: "Nenhum cartão cadastrado. Cartões são opcionais: ao importar uma fatura, os
    cartões que aparecerem nela são criados automaticamente."
- **Delete confirmations:**
  - Account: "Excluir {name}? Os cartões desta conta e as regras de tag que usam esta conta ou
    seus cartões também serão excluídos."
  - Card: "Excluir o cartão final {digits}? As despesas já lançadas continuam ligadas a ele, e
    as regras de tag que usam este cartão serão excluídas."
- **Errors:**
  - Account 409: "Esta conta tem despesas ou despesas recorrentes. Exclua-as ou mude-as de
    conta antes de excluir a conta."
  - Card 409, on the digits field: "Esta conta já tem um cartão com esses 4 dígitos."
  - Detail 404: "Conta não encontrada."
- **Pagination:** the nav is labelled "Paginação". Buttons "Página anterior" and "Próxima
  página"; text "Página {page} de {total}".
- **Live region:** the announcements in the section 2.1 table.

## 4. Screens, routes and navigation

### 4.1 Routes (`src/app/(app)/`, thin pages: metadata plus the View)

| Route | View | Title |
|---|---|---|
| `/accounts` | `BankAccountsListView` | "Contas e cartões" |
| `/accounts/new` | `BankAccountFormView mode="create"` | "Nova conta" |
| `/accounts/[id]` | `BankAccountDetailView` (account and its cards) | the account's name (client), "Conta" as metadata |
| `/accounts/[id]/edit` | `BankAccountFormView mode="edit"` | "Editar conta" |

The guard in `proxy.ts` already covers them. A malformed or unknown `id` → `NotFoundError` →
the view renders the not-found state with a link back to the list. Core answers 404 for
another user's account too, so nothing leaks.

### 4.2 Navigation

- `NAV_CONFIG` gets `{key: 'accounts', href: '/accounts', icon: CardIcon}` (a new icon in
  `icons.tsx`, `aria-hidden`).
- In F2 the bar has two items, so there is no "Mais" yet. Q2 decides where the item goes from
  F3 on.
- `isCurrent` already marks `/accounts/*` as current.

### 4.3 Layouts (mobile first; `lg` and up in brackets)

- **List:**
  - Page header: `h1` and a "Nova conta" button. The button is full width under the title on
    phones [and on the right from `sm`]. No floating button: it would cover the bottom bar.
  - The list is a `ul` of rows, each one **link** to the detail page (the whole row, ≥ 56 px).
    The row shows the name, a "Nubank · Fecha dia 1 · Vence dia 9" line and a chevron (hidden
    from assistive technology).
  - The list is one column [max width `3xl`].
  - Pagination sits below the list.
- **Form page:** one column [max width `xl`].
  - Fields: Banco, Apelido, then the two days side by side from 360 px, since they are short.
  - Below the days: a help box with the explanation and the live example
    (`aria-live="polite"`, updated when both days are valid; nothing while they are invalid).
  - The edit hint appears in edit mode only.
  - Actions: "Salvar" (primary) and "Cancelar" (a link back). Stacked full width on phones
    [inline, right-aligned].
- **Detail:**
  - `h1` with the account name, and a summary list (`dl`): Banco, Fechamento, Vencimento, plus
    the live example for today.
  - Actions: "Editar" (link) and "Excluir conta" (button → `ConfirmDialog`).
  - The "Cartões" section (`h2` with `tabIndex=-1`) has an "Adicionar cartão" button and a
    `ul` of cards. Each card row shows "Final 9420" and the nickname, plus two buttons with
    full accessible names: "Editar cartão final 9420" and "Excluir cartão final 9420"
    (44×44; icon and visible text from `sm`, icon only on phones with the accessible name).
  - The cards list has its own pagination (`?cardsPage=`).
  - One column [two columns from `lg`: account summary left, cards right].
- **Card dialog:** HeroUI `Modal`, labelled by its heading, full screen below `sm` [centred,
  max width `md`].
  - Fields: Últimos 4 dígitos, Apelido. Footer: Cancelar, Salvar.
  - Esc and Cancelar close it; focus is trapped while open and restored on close (React Aria).
  - An error summary appears inside the dialog, as in F1.
- **States:**
  - Loading: `LoadingState` (`aria-busy` on the region, visually skeleton rows).
  - Error: `ErrorState` with "Tentar novamente", which refetches.
  - Empty: `EmptyState` with the call to action.
  - Every state keeps the `h1`, so focus after navigation has a target.

## 5. MVVM files (new unless marked)

```
src/features/accounts/
  domain/
    entities/bank.entity.ts, bank-account.entity.ts, card.entity.ts   (+ displayName)
    repositories/bank.repository.ts, bank-account.repository.ts, card.repository.ts
    validation/bank-account.schema.ts, card.schema.ts
    services/bill-schedule.ts
  application/use-cases/
    list-banks.use-case.ts
    list-bank-accounts.use-case.ts, get-bank-account.use-case.ts,
    create-bank-account.use-case.ts, update-bank-account.use-case.ts, delete-bank-account.use-case.ts
    list-cards.use-case.ts, create-card.use-case.ts, update-card.use-case.ts, delete-card.use-case.ts
  infrastructure/
    api/banks.api.ts, bank-accounts.api.ts, cards.api.ts
    api/bank.response.ts, bank-account.response.ts, card.response.ts   (zod + compile-time check vs core-schema)
    mappers/bank.mapper.ts, bank-account.mapper.ts, card.mapper.ts
    repositories/bank.repository.impl.ts, bank-account.repository.impl.ts, card.repository.impl.ts
  presentation/
    query-keys.ts                         (['banks'], ['bank-accounts', {page}], ['bank-account', id], ['cards', accountId, {page}])
    view-models/
      use-banks.view-model.ts             (cached list + name lookup)
      use-bank-accounts-list.view-model.ts
      use-bank-account-form.view-model.ts (create | edit; live bill example)
      use-bank-account-detail.view-model.ts (load + delete)
      use-cards.view-model.ts             (list + delete)
      use-card-form.view-model.ts         (create | edit in the dialog)
    components/
      bank-accounts-list-view.tsx, bank-account-row.tsx
      bank-account-form-view.tsx, bill-days-help.tsx
      bank-account-detail-view.tsx, cards-section.tsx, card-row.tsx, card-form-dialog.tsx
src/shared/
  presentation/components/confirm-dialog.tsx, pagination.tsx, form-dialog.tsx
  presentation/hooks/use-page-param.ts    (reads/writes ?page or a named param, clamps)
  presentation/components/icons.tsx       (modified: CardIcon)
  presentation/navigation/nav-items.ts    (modified: accounts entry)
  di/container.ts                         (modified: the 10 use cases)
src/app/(app)/accounts/page.tsx, new/page.tsx, [id]/page.tsx, [id]/edit/page.tsx
messages/pt-BR.json                       (modified: accounts.*, validation.*, shell nav label)
```

**Use cases:**
- Each validates its input with the schema, where there is one, and delegates to the
  repository. The list use cases take a `PageRequest`.
- `ListBanks` takes none, asks for `pageSize: 100` and fails on more than one page.
- `DeleteBankAccount` turns a `ConflictError` into a domain `AccountInUseError`, so the
  ViewModel doesn't depend on HTTP status semantics.
- `CreateCard` and `UpdateCard` turn a `ConflictError` into `DuplicateCardDigitsError`.

Both new errors extend `AppError` (kind `conflict`) in the feature's domain.

**ViewModels** return plain data and callbacks:
- `useBankAccountsListViewModel()` returns `{state: 'loading'|'error'|'empty'|'ready',
  items: [{id, name, bankName, closingDay, dueDay, href}], page, totalPages, goToPage, retry}`.
- The detail VM returns the account, the `deleteDialog` state (`open`, `confirm`,
  `isPending`, `errorKey`), `notFound`, and the bill example.

## 6. Work split

- **Back-end developer:** nothing. No core change.
- **Front-end developer:** everything in section 5, then the test changes in section 7.3 if
  the user approves Q6. Order, each step TDD:
  1. Domain: schemas, `bill-schedule`, entities.
  2. Infrastructure, then use cases, then the container.
  3. Shared `use-page-param`, `pagination`, `confirm-dialog` and `form-dialog`.
  4. ViewModels, then Views and routes, then navigation.
  5. E2E.

  Steps 1–2 and step 3 don't depend on each other.
- **Software engineer:** review the diff (step 3 of the loop).
- **Tester:** the full suites, then exploratory testing at 320 / 360 / 1280 px, keyboard only,
  and VoiceOver or NVDA spot checks on the dialogs.

## 7. Test plan (written first; Vitest mirrors `src/` under `front/tests/`)

### 7.1 Vitest

**Domain**
- `domain/validation/bank-account.schema.test.ts`:
  - Days: `"1"` and `"31"` accepted; `""` gives `required`; `"0"`, `"32"`, `"1.5"`, `"1a"`,
    `"-1"` give `day.range`; `" 9 "` → 9.
  - Nickname: 60 emoji accepted, 61 rejected (code points); trimmed; `"   "` → none.
  - `bankCode` required on create; absent from the update schema.
- `domain/validation/card.schema.test.ts`: `"9420"` and `" 9420 "` accepted; `"942"`,
  `"94201"`, `"94a0"`, `"９４２０"` (full-width digits) and `""` rejected.
- `domain/services/bill-schedule.test.ts`:
  - Core's `bank_account_test.go` InvoiceCompetence table copied case for case (including
    "closing clamped to february" and the year turn). A comment names the source; when core's
    table changes, this one changes too.
  - `billFor` gives `closesOn` and `dueOn` for: a purchase on the closing day, the day
    before, closing day 31 in February and April, and due ≤ closing.
- `domain/entities/bank-account.entity.test.ts`: `displayName` with a nickname, without one,
  and with an unknown bank.

**Infrastructure**
- `infrastructure/api/*.api.test.ts`, with a fake `HttpClient`:
  - Paths, page query (defaults dropped) and bodies (create sends `nickname` only when given;
    PATCH sends every editable field).
  - A malformed response → `UnexpectedResponseError`.
- `infrastructure/api/*.response.test.ts`: required fields; an extra field is ignored.
- `infrastructure/mappers/*.mapper.test.ts`: `""` → `null` nickname.
- `infrastructure/repositories/*.impl.test.ts`: mapping of a page.

**Application**
- `application/use-cases/*.use-case.test.ts` (10 files):
  - Invalid input is rejected without calling the repository.
  - Delegation works.
  - `ListBanks` with `totalPages > 1` → `UnexpectedResponseError`.
  - `Conflict` → `AccountInUseError` / `DuplicateCardDigitsError`.

**Shared presentation**
- `pagination.test.tsx` (by role):
  - Nav "Paginação"; "Página 2 de 5".
  - Previous is disabled on page 1 and next on the last page.
  - Hidden when `totalPages <= 1`.
  - Buttons are 44 px (`min-h-11` class).
- `use-page-param.test.ts`: a missing, `"abc"`, `"0"` or `"-1"` page → 1; above the total →
  `replace` to the last page; the param name is configurable.
- `confirm-dialog.test.tsx`:
  - Role `alertdialog` with a name; focus on Cancelar when it opens.
  - Confirm calls back; pending disables both buttons.
  - The error is shown with role `alert`; Esc closes it and focus returns to the trigger.
- `form-dialog.test.tsx`: labelled by its heading; Esc closes it; focus is restored.

**Feature presentation**
- `use-bank-accounts-list.view-model.test.ts`: the four states; the name comes from the
  banks lookup; the page comes from the URL.
- `use-bank-account-form.view-model.test.ts`:
  - Create → `createBankAccount` → `replace('/accounts/<id>')` and the announcement.
  - Edit is prefilled and sends every field.
  - 422 → root `errors.validation`; 404 on edit → not-found state.
  - The live example updates and is `null` while the days are invalid.
- `use-bank-account-detail.view-model.test.ts`:
  - 404 → `notFound`.
  - Delete success → `replace('/accounts')`, announcement, queries invalidated.
  - `AccountInUseError` → dialog `errorKey`, still open.
- `use-cards.view-model.test.ts`: delete invalidates the cards query and moves focus to the
  heading; the last item of a page → previous page.
- `use-card-form.view-model.test.ts`: create and edit; `DuplicateCardDigitsError` → field
  error on `lastDigits`; the dialog closes on success.
- `bank-accounts-list-view.test.tsx`: rows are links with the name; the empty state has a
  "Nova conta" link; the error state's "Tentar novamente" refetches.
- `bank-account-form-view.test.tsx`:
  - The labels exist; the error summary lists the fields.
  - The bank is read-only text in edit mode.
  - The help text and live example are present; the edit hint appears only in edit mode.
- `bank-account-detail-view.test.tsx`: the summary list; Editar link; Excluir opens the
  dialog with its text; the 409 message appears.
- `cards-section.test.tsx` and `card-form-dialog.test.tsx`:
  - Buttons have the full names with the digits.
  - The add dialog opens, validates and closes.
  - Focus returns to "Adicionar cartão"; after delete it goes to the "Cartões" heading.
- `tests/shared/presentation/navigation/nav-items.test.ts` (**new file**): "Contas" is present,
  and current on `/accounts` and on `/accounts/x`, but not on `/accountsx`.

### 7.2 Playwright (`front/e2e/accounts/`, projects `mobile` and `desktop`, ADR 0029/0030)

Fixtures in `e2e/fixtures/accounts.ts` create data through `request` with the page's cookies,
`Origin` and `X-CSRF-Protection`, so specs don't click through setup: accounts, cards, and one
**expense** (`POST /bff/core/expenses`, core already supports it) for the 409 case.

| Spec | Covers |
|---|---|
| `accounts.spec.ts` | Empty state → "Nova conta" → fill the form → detail page with "Conta criada." in the live region → edit the days (the live example changes) → list shows the new days → delete → empty again |
| `cards.spec.ts` | Add a card → duplicate digits shows the field message → edit the nickname → delete; focus lands on "Cartões"; the digits can be added again |
| `delete-conflict.spec.ts` | An account with an expense → delete → the 409 message in the dialog → close → the account is still listed |
| `not-found.spec.ts` | `/accounts/<random uuid>` and `/accounts/abc` → "Conta não encontrada" with a link back |
| `pagination.spec.ts` | 21 accounts via the fixture → "Página 1 de 2" → next → URL `?page=2` → reload keeps it → back returns to page 1; `?page=99` corrects to 2 |
| `keyboard.spec.ts` (desktop) | Keyboard only: create an account, open the card dialog, Tab stays trapped, Esc restores focus, the confirm dialog opens with focus on Cancelar |
| `layout.spec.ts` (mobile) | 320 and 360 px with no horizontal scroll on list, form, detail and dialog; row, card-action and pagination targets ≥ 44×44; the card dialog is full screen |
| `a11y.spec.ts` | axe in both themes (`SCHEMES`) on: list empty, list with items, form empty and with errors, detail with cards, card dialog open, confirm dialog with the 409 error |

### 7.3 Small test tasks carried from review §12.2 (need Q6 approval: existing test)

`e2e/shell/theme.spec.ts`:
- **N1:** the touch-target test measures `[data-slot="radio-content"]` (the clickable label)
  as well as the root, both ≥ 44 px high.
- **N3:** `appearance()` sets `fillStyle = '#ff00ff'` before the computed colour and throws if
  the pixel is still magenta, so a colour-parse failure is explicit.
- **N2:** drop the `toBe(16)` width poll; `stableBox` already waits.
- **N4:** rename "honours the stored choice on first paint" to "honours the stored choice on
  load".

Those four are the only changes to existing tests in F2. The shell tests I checked
(`app-shell-view.test.tsx`, `bottom-nav.test.tsx`) use their own item lists, or don't pin the
number of nav items, so adding "Contas" leaves them untouched. The E2E
`e2e/shell/layout.spec.ts` checks the bottom bar and the 44 px targets of "Início" and the
account menu; a second bar item doesn't change what it asserts. If any existing test does fail
because of the new nav item, the developer stops and reports it; it isn't adjusted silently.

## 8. Verification

From `front/`:

```bash
pnpm lint && pnpm typecheck && pnpm test && pnpm build
pnpm e2e                                  # needs docker compose up -d postgres (expenses_e2e)
```

From `core/`: no change, so `go test ./...` must stay green. Nothing is regenerated
(`pnpm api:types` must show no drift).

**Smoke test** (real core, `pnpm dev`; report statuses and counts only, never personal data):
1. Register, then open "Contas": the empty state shows.
2. Create a Nubank account, closing day 1 and due day 9. The example says a purchase today
   goes to the bill that closes on the next 1st and is due on the 9th.
3. Add card `1234`. Adding `1234` again gives the field error.
4. Create an expense on the account through the API (curl through the BFF is fine). Deleting
   the account gives the 409 message.
5. Delete the expense, then delete the account: the list is empty.
6. Repeat on a 360 px viewport and with keyboard only.

## 9. Risks

- **`bill-schedule.ts` drifting from core.** Mitigated by copying core's test table and by
  ADR 0036's rule that core's answer always wins (the example is explanation only; nothing is
  saved from it).
- **More banks than one page.** `ListBanks` fails loudly instead of silently missing names.
- **A deleted card in F3's expense lists.** Expenses keep pointing to deleted cards, but
  `GET /bank-accounts/:id/cards` doesn't return them, and the `Expense` schema has only
  `cardId`, not the digits. So F3 can't show "Final 1234" for such a card without a core change
  (for example, adding `cardLastDigits` to the expense DTO). This doesn't affect F2; it is noted
  for the F3 plan, where it will be decided.

## 10. Review 1 — 2026-12-10

**Verdict: not approved yet.** There is one blocker: the suite is red. Its fix is specified and
already approved below, so it isn't waiting on a decision. There are also three important
findings. All four are small; once fixed, a short re-review covers only them.

**What I checked:**
- Layering, use cases and errors:
  - Domain, application, infrastructure and presentation are split as in section 5.
  - Use cases re-validate their input with the schema.
  - A 409 becomes `AccountInUseError` or `DuplicateCardDigitsError` in the use case.
- Contract and data:
  - Response schemas are checked at compile time against `core-schema`.
  - Path IDs are `encodeURIComponent`-ed, and the BFF's B1 guard refuses `%2F`.
  - No optimistic updates; each mutation invalidates the right query keys.
- The page lives in the URL, with clamping.
- Dialogs: `alertdialog` with focus on Cancelar, the 409 shown inside it, Esc closes it.
  Focus returns to the opener, or moves to "Cartões" after a card delete.
- `bill-schedule.ts` is a faithful port of `InvoiceCompetence`, including the clamped
  `closesOn`, and its test copies core's table.
- Accessibility and layout:
  - Accessible names of the card actions contain their visible text (WCAG 2.5.3).
  - Targets are at least 44 px.
  - No literal text in JSX.
- No core change and no new dependency.

**Commands I ran:**
- `pnpm lint` and `pnpm typecheck`: clean.
- `pnpm test`: 79 files, 514 passed and 1 failed (`tests/i18n/messages.test.ts`).
- I didn't re-run Playwright; the developer reports 136 passed.

### 10.1 Test integrity: changes to existing tests

| Change | Ruling |
|---|---|
| `e2e/shell/theme.spec.ts`, N1–N4 | **Accepted.** The user approved it (Q6). The diff matches section 7.3: it sets the `#ff00ff` sentinel and throws if it stays, measures the label as well as the root, drops the `toBe(16)` poll, and renames the test. |
| `tests/support/render.tsx` | **Accepted.** `makeContainer` only gains defaults for the 10 new use cases. No existing default or behaviour changes. |
| `tests/i18n/messages.test.ts`, "parses every message as ICU" | **Approved by me** (directive 3: not sensitive), **in the derived form, not the longer fixed list.** The test keeps its name and its `problems` must stay `[]`. Replace the fixed `{name, minutes}` with values built per message: collect the argument names with `/\{\s*([A-Za-z_]\w*)\s*[,}]/g` and give each the value `1`. A number works for plain, `plural`, `number` and `date` arguments. Later phases then never touch this test, and it checks every message, not only those whose arguments happen to be in a list. |
| Shared `e2e/fixtures/axe.ts` (deviation 9) | **Approved by me** (not sensitive). Move the exclusion into the shared `expectNoA11yViolations`, **narrowed to the transient node only**: `.exclude('[role="log"][aria-live="assertive"] > [role="img"][aria-labelledby]')`. Delete the local `expectNoA11yViolationsIgnoringAnnouncer` and keep a comment that names the library. It is a false positive: React Aria's `LiveAnnouncer` (`react-aria/dist/private/live-announcer/LiveAnnouncer.mjs:87-99`) appends a `role="img"` div whose `aria-labelledby` target may already be gone, and removes it after a timeout. It is speech-only and never visible. Every later phase with fields will hit it. |

### 10.2 Findings

**Blocker**
- **B1 — the suite is red** (`tests/i18n/messages.test.ts`, "parses every message as ICU").
  Apply the approved change in 10.1. Before that, show the test failing on the new messages,
  then green.

**Important**
- **I1 — focus is lost at the last or first page**
  (`src/shared/presentation/components/pagination.tsx:21-36`).
  - The problem: pressing "Próxima página" to reach the last page disables the button that
    has focus, so focus falls to `<body>` (WCAG 2.4.3). A keyboard user is thrown to the top
    of the page, and a screen reader says nothing about the new page.
  - The fix:
    - When the button that was pressed becomes disabled, move focus to the other pagination
      button. Keep a ref per button and run an effect on `page`.
    - Announce "Página {page} de {total}" through the live region on a page change. One
      announcement per user action, not on the first load.
  - Tests:
    - In `pagination.test.tsx`, with keyboard only, go to the last page: focus is on "Página
      anterior". Go back to the first: focus is on "Próxima página".
    - In `e2e/accounts/pagination.spec.ts`, assert focus after "Próxima página" on page 1 of 2.
- **I2 — accounts imports a helper from the auth feature.**
  `use-bank-account-form.view-model.ts:8` and `use-card-form.view-model.ts:7` import
  `collectFieldErrors` from `features/auth/presentation/view-models/auth-form-support`.
  Features must not depend on each other (ADR 0017); every form in F3–F9 would copy this.
  - Move `auth-form-support.ts` to `src/shared/presentation/forms/collect-field-errors.ts`
    (same function) and update the imports, the auth ones included.
  - Moving its test file with it is a rename, not a change in what it asserts, and is
    acceptable.
- **I3 — one test file per source file (deviation 8).** CLAUDE.md requires it, and the plan
  listed the files. The merged files are:
  - `application/use-cases/bank-account-use-cases.test.ts` and `card-use-cases.test.ts`,
    which cover 9 use cases;
  - `infrastructure/api/responses.test.ts`;
  - `infrastructure/mappers/mappers.test.ts`;
  - `infrastructure/repositories/repositories.test.ts`.

  Split them by source file. They are tests from this phase, so splitting them doesn't count
  as changing existing tests, but **no assertion may be dropped**: the count of `it(` must
  match before and after. `tests/features/accounts/i18n/account-messages.test.ts` mirrors no
  source file; move its case into the `*.schema.test.ts` files or into
  `tests/i18n/messages.test.ts`. The latter is an addition only, not a change to an existing
  assertion.

**Nits**
- **N1 — live example announced on every keystroke** (`bill-example-text.tsx:34-40`, risk g).
  A day has at most two digits, so typing "25" queues two polite messages. Debounce the text
  of the screen-reader version (about 600 ms) or update it on blur of a day field. The
  visible text stays immediate.
- **N2 — `EmptyState title=""`** (`cards-section.tsx:63`) renders an empty, bold `<p>`.
  Make `title` optional in `EmptyState` and leave it out there.
- **N3 — tests not captured red** (risk e): the View and E2E tests weren't seen failing first.
  The ViewModel and domain tests were, and the Views are thin, so I accept it. The I1 tests
  must be captured red.

### 10.3 Rulings on the reported deviations

1. **The day schema accepts a string or a number:** accepted. It makes re-parsing in the use
   case idempotent, and it is documented in `fields.ts`.
2. **The card dialog unmounts on close:** accepted. Focus return to the opener is tested
   (`cards-section.test.tsx:49`), and the `key` on the dialog resets the form between cards.
3. **AlertDialog — Esc closes it, the backdrop doesn't, and Esc is disabled while pending:**
   accepted. Esc must close a dialog; the backdrop setting prevents an accidental dismiss of
   a destructive action.
4. **`danger-soft` confirm button for contrast:** accepted (ADR 0030 wins).
5. **Primary button first in the DOM, then `flex-row-reverse`:** accepted. On `sm` and up,
   Tab goes Salvar → Cancelar while Salvar sits on the right. That is common and not a 2.4.3
   failure, because the order keeps its meaning. Use it everywhere so it stays consistent.
6. **The visible example is `aria-hidden`, with a polite screen-reader copy using long
   dates:** accepted. See N1 for the debounce.
7. **Page cap of 1,000,000:** accepted. It is treated as malformed rather than sent to core.
8. **The `grid-cols-1` fix:** accepted.

(Deviation 9 is ruled in 10.1, and deviation 8 is I3.)

### 10.4 Re-review, 2026-12-10

**Verdict: F2 approved.** No blocker or important finding is left.

- **B1, fixed.** `messages.test.ts` keeps its name and its `problems === []` assertion. Each
  message now gets its argument names from the specified regex, set to `1`. The developer
  showed it red, then green.
- **I1, fixed** (`pagination.tsx`).
  - The button that was pressed (previous or next) is recorded in a ref. After the page
    changes, an effect announces "Página X de Y" once. If that button is now disabled, focus
    moves to the other one.
  - Page changes the user didn't make (back button, URL clamping) aren't announced and leave
    focus alone, which is correct.
  - Two unit tests were captured red. The E2E assertions were not, which is acceptable
    because the unit tests prove the behaviour.
- **I2, fixed.** `collectFieldErrors` now lives in
  `src/shared/presentation/forms/collect-field-errors.ts`, and the auth feature imports it
  from there. No file under `features/accounts` imports from `features/auth`.
- **I3, fixed.** There is one test file per source file: 10 use cases, 3 API, 3 response
  schemas, 3 mappers and 3 repositories. Test counts:

  | Group | Before | After |
  |---|---|---|
  | Use cases | 16 | 16 |
  | Mappers | 3 | 3 |
  | Repositories | 3 | 3 |
  | Response schemas | 2 | 6 |

  The response schemas went from 2 to 6 because each original case covered three schemas.
  Each schema now has an accept case (extra fields ignored) and a reject case, and the
  account and card schemas reject two malformed payloads each. The message-key check moved
  into both schema test files.

  I couldn't diff the deleted merged files: they were never tracked. So "no assertion
  dropped" rests on the counts above plus reading the new files, which cover required fields,
  extra fields and wrong types for each schema.
- **The axe exclusion is exactly as specified.** It lives in the shared `e2e/fixtures/axe.ts`:
  `[role="log"][aria-live="assertive"] > [role="img"][aria-labelledby]`, with a comment naming
  React Aria's `LiveAnnouncer`. The local helper is gone.
- **N1, fixed.** The screen-reader copy waits 600 ms after the last keystroke and is cleared
  at once when the example becomes invalid. Changing the developer's own new form-view test
  to `waitFor` with a 2 s timeout is acceptable: the intent is unchanged and the margin is
  enough.
- **N2, fixed.** `EmptyState`'s `title` is optional and isn't rendered when absent.
- **New nit (optional):** the moved `collect-field-errors.ts` has no test of its own (it never
  had one). Add `tests/shared/presentation/forms/collect-field-errors.test.ts` (order kept,
  non-string messages skipped) when the next form phase touches it.

**Commands I ran:** `pnpm lint` and `pnpm typecheck` were clean, and `pnpm test` passed: 91
files, 521 tests. I didn't re-run Playwright; the developer reports 136 passed.

## 11. Pass 1 fixes (user review) — front-end developer, test-first

The user's hand review found two design gaps, not bugs against the plan: there is no way back
to the list, and the detail page's two halves don't read as "the account" and "its cards".
Neither changes an architectural decision, so there is no new ADR; the back-link pattern is
recorded here and in 11.1 for later phases.

### 11.1 Back navigation: a back link above the `h1` (pattern for every sub-page)

**Decision: a back link, not a breadcrumb.**
- The hierarchy is at most three levels deep: list → item → edit.
- On a 360 px phone, a breadcrumb "Contas › Nubank Pessoal › Editar" wraps or truncates, and
  each crumb is a small target.
- A single back link is one 44 px target and repeats nothing the `h1` already says.

**The pattern:**
- `PageHeader` gets an optional `back?: { href: string; label: string }` prop. When it is set,
  `BackLink` renders **above the `h1`, in DOM order too**, so the visual order and the focus
  order match.
- `useRouteFocus` keeps focusing the `h1` after navigation; the back link is one Shift+Tab
  away.
- `BackLink` (`src/shared/presentation/components/back-link.tsx`, new) is a Next `Link`:
  - **Look:** an inline row with a `ChevronLeftIcon` (`aria-hidden`, new in `icons.tsx`) and
    the destination's short name as visible text, e.g. "Contas". Tertiary text style with an
    underline on hover, and the visible focus ring.
  - **Size and placement:** `min-h-11`, with enough inline padding for at least 44×44. It is
    in the page flow, not fixed, so the top bar and bottom bar can't cover it.
  - **Accessible name:** `aria-label` "Voltar para {label}", which contains the visible text
    (WCAG 2.5.3).
  - A plain link, not inside a `nav` and without `aria-current`: it's one link, not a trail.
- **Where it points:**

  | Page | Visible text | Accessible name | `href` |
  |---|---|---|---|
  | `/accounts/[id]` | "Contas" | "Voltar para Contas" | the remembered list URL (below), else `/accounts` |
  | `/accounts/new` | "Contas" | "Voltar para Contas" | the remembered list URL, else `/accounts` |
  | `/accounts/[id]/edit` | "Conta" | "Voltar para a conta" | `/accounts/[id]` |
  | `/accounts/[id]` not found, loading or error | "Contas" | "Voltar para Contas" | as for the detail page |

  - The existing "Cancelar" links keep their targets, except on `/accounts/new`, where
    Cancelar uses the same remembered list URL.
  - The not-found page keeps its "Voltar para as contas" button and also gets the header back
    link.
- **Remembering the list page (cheap):**
  - A small Zustand store, `src/shared/presentation/navigation/return-to.store.ts` (new):
    - `remember(section, href)`;
    - `hrefFor(section, fallback)`, which returns the remembered href **only if it starts
      with `fallback`** (same section), else `fallback`.
  - `useBankAccountsListViewModel` calls `remember('accounts', <pathname + search>)` in an
    effect whenever the page changes, so its value is `/accounts?page=2`.
  - The store is in memory only. After a reload or in a new tab, the back link goes to
    `/accounts`. That is good enough, and nothing goes in `localStorage`.
- **Messages:** `common.backTo` "Voltar para {target}"; `accounts.back.list` "Contas";
  `accounts.back.account` "Conta"; `accounts.back.accountTarget` "a conta".
- **Later phases** use `PageHeader back={…}` on every detail and sub-page, and remember their
  list URL through the same store.

### 11.2 Account detail: two labelled surfaces

- **Layout:** two sections, each with an `h2` as its first child, in a grid:
  - phones: one column, account first;
  - `lg` and up: `grid-cols-5`, account `col-span-2` and cards `col-span-3`, `items-start`,
    `gap-6`.
- **Both sections use the same surface:** a HeroUI `Card`, or `rounded-xl border
  border-border bg-surface p-4 sm:p-6` if `Card` doesn't let us render an `h2`. Each section
  has `aria-labelledby` pointing to its `h2`, so both are named `region` landmarks.
  1. **"Dados da conta"** (`h2#account-info-heading`, new): the `dl` (Banco, Fechamento,
     Vencimento) without its own border (the surface is the frame now), then the bill example,
     then the actions "Editar conta" and "Excluir conta". The actions are inside this section,
     so they read as account actions.
  2. **"Cartões"**: the `h2` keeps its name and `id="cards-heading"` (the focus target after
     a card delete). Below it, a description line: "Cartões da conta {name}" (`text-muted`,
     linked by `aria-describedby` on the section), then "Adicionar cartão", the list and the
     pagination. Card rows sit on `bg-background` inside the section's `bg-surface`, so they
     read as nested.
- `CardsSection` gets an `accountName` prop for the description, and stays usable on its own.
- **Messages:** `accounts.detail.infoTitle` "Dados da conta"; `accounts.cards.description`
  "Cartões da conta {name}"; `accounts.detail.edit` becomes "Editar conta". The edit link is
  now one of two actions next to "Excluir conta", and the specific name avoids a generic
  "Editar" next to the card rows' "Editar" buttons.
- **Contrast:** only existing tokens (`bg-surface`, `border-border`, `text-muted`), checked
  by axe in both themes.

### 11.3 Files

| File | Change |
|---|---|
| `src/shared/presentation/components/back-link.tsx` | New |
| `src/shared/presentation/components/icons.tsx` | Add `ChevronLeftIcon` |
| `src/shared/presentation/components/page-header.tsx` | Optional `back` prop, rendered above the `h1` |
| `src/shared/presentation/navigation/return-to.store.ts` | New |
| `src/features/accounts/presentation/view-models/use-bank-accounts-list.view-model.ts` | `remember` the list URL |
| `src/features/accounts/presentation/view-models/use-bank-account-detail.view-model.ts`, `use-bank-account-form.view-model.ts` | Expose `backHref` and `backLabel` |
| `src/features/accounts/presentation/components/bank-account-detail-view.tsx` | Back link; two sections (11.2) |
| `src/features/accounts/presentation/components/cards-section.tsx` | Surface, description, `accountName` prop |
| `src/features/accounts/presentation/components/bank-account-form-view.tsx` | Back link; Cancelar on create uses the remembered URL |
| `src/features/accounts/presentation/components/account-not-found.tsx` | Header back link |
| `messages/pt-BR.json` | Keys in 11.1 and 11.2 |

### 11.4 Tests (write first; see each fail)

**Vitest — new files:**
- `tests/shared/presentation/components/back-link.test.tsx`:
  - Role `link`, name "Voltar para Contas", the right `href`.
  - The icon is hidden from assistive technology.
  - The visible text is contained in the name.
  - It has the `min-h-11` class.
- `tests/shared/presentation/components/page-header.test.tsx`:
  - With `back`, the link comes **before** the `h1` in DOM order
    (`compareDocumentPosition`).
  - Without `back`, there is no link.

  These go in a new file because `state-components.test.tsx` is an F1 test and stays
  untouched.
- `tests/shared/presentation/navigation/return-to.store.test.ts`:
  - Gives the fallback when nothing is remembered.
  - Remembers `/accounts?page=2`.
  - Ignores an href outside the section (e.g. `/other`) and gives the fallback.

**Vitest — cases added to this phase's files:**
- `use-bank-accounts-list.view-model.test.tsx`: on `?page=2` the store holds
  `/accounts?page=2`.
- `bank-account-detail-view.test.tsx`:
  - The back link goes to the remembered href, else `/accounts`.
  - There are two regions, "Dados da conta" and "Cartões", in that DOM order.
  - "Editar conta" and "Excluir conta" are inside "Dados da conta".
  - The "Cartões" region's description includes the account name.
  - The back link is present in the loading and error states.
- `bank-account-form-view.test.tsx`:
  - Create: the back link and Cancelar go to the remembered list URL.
  - Edit: the back link is "Voltar para a conta" → `/accounts/<id>`.
- `cards-section.test.tsx`: the description "Cartões da conta {name}"; focus still goes to the
  "Cartões" heading after a delete.

**Playwright:**
- `e2e/accounts/navigation.spec.ts` (new; mobile and desktop):
  - Create 21 accounts with the fixture, then go to page 2 and open an account.
  - **Real-mouse click** on the back link (`page.mouse.click` at the centre of its
    `boundingBox`). The URL is `/accounts?page=2`, and the list `h1` is focused.
  - From `/accounts/<id>/edit`, the back link → `/accounts/<id>`.
  - From `/accounts/new`, the back link → the list.
  - After a reload of the detail page, the back link → `/accounts`.
- `e2e/accounts/layout.spec.ts`, cases added:
  - **Mobile:** the back link is at least 44×44, and `document.elementFromPoint` at its centre
    is the link (not covered by the top bar). "Dados da conta" is above "Cartões" (box `y`),
    with no horizontal scroll at 320 px.
  - **Desktop:** the two regions are side by side (same top, account on the left).
- `e2e/accounts/a11y.spec.ts`: axe in both themes on the detail page with the back link and
  both surfaces, and on the edit page with its back link.

### 11.5 Changes to existing F2 tests: approved

These tests are new in this phase, so **mechanical** updates that keep their intent are
approved. They are:
- `bank-account-detail-view.test.tsx`: queries that pinned the old structure (the `dl`
  outside a region, the "Editar" link name, which becomes "Editar conta").
- `e2e/accounts/accounts.spec.ts` and `e2e/accounts/keyboard.spec.ts`: wherever they click
  "Editar" by name.
- `e2e/accounts/a11y.spec.ts`: the same renames.

No assertion may be dropped or weakened, and no F1 test may change. List every edit, with
before and after, in the report.

**Verification:**
- From `front/`: `pnpm lint && pnpm typecheck && pnpm test && pnpm build && pnpm e2e`.
- By hand at 360 px: list page 2 → account → back returns to page 2. Then account → Editar →
  back returns to the account.

### 11.6 Review of §11, 2026-12-10

**Verdict: approved.** No blocker or important finding.

**What matches §11:**
- **`BackLink`:**
  - Its accessible name, "Voltar para {target}", contains the visible text. `ariaTarget`
    gives "Voltar para a conta" with "Conta" visible.
  - The chevron is hidden from assistive technology, the link is 44×44, and it is rendered
    before the `h1` by `PageHeader`.
- **Return-to store:** in memory, same-section check (`fallback`, `fallback?…` or
  `fallback/…`), fallback to the section root, and nothing in `localStorage`. The list
  ViewModel remembers its `pathname?search`.
- **Detail page:**
  - Two bordered `section` regions, each named by its `h2`: "Dados da conta" (holding the
    `dl`, the example, "Editar conta" and "Excluir conta") and "Cartões" (id kept, described
    by "Cartões da conta {name}").
  - The grid is one column, then `2fr/3fr` with `items-start` from `lg`.
  - The developer used a bordered section instead of HeroUI `Card`. The plan allowed either.
- **Form and not-found pages:** the form's back link and Cancelar use `backHref`. The
  not-found page has the header link, and its old button is kept.

**Existing tests edited (all from this phase, approved in §11.5 and in the ruling on
`accounts.spec.ts:48`):**
- `bank-account-detail-view.test.tsx:21` and `:131`: "Editar" became "Editar conta".
- `accounts.spec.ts:34`: the same rename. `accounts.spec.ts:48` gets `exact: true` on the nav
  "Contas" link.
- `layout.spec.ts:59`: "Editar conta" with `exact: true`; the 44 px assertion is unchanged.

These files were never tracked, so I can't diff them against their old versions. The current
lines show only the renames and keep every assertion.

**Tests:** the new Playwright specs weren't captured red. That's accepted: the behaviour is
also covered by the Vitest cases, which were. `layout-desktop.spec.ts` is a separate file
because `layout.spec.ts` skips non-mobile projects in a file-level `beforeEach`. That's
accepted, and it changes no existing test.

**Commands I ran:** `pnpm lint` and `pnpm typecheck` were clean, and `pnpm test` passed: 94
files, 542 tests.

**Process note, not a code finding:** `git diff --cached` shows a **staged rename**
`auth-form-support.ts → shared/presentation/forms/collect-field-errors.ts`. Somebody ran
`git mv` or `git add`, which is a git write that agents must not do (directive 4). The
content is correct. The main session should tell the user it is in the index before the
commit.

### 11.7 Review of the tester pass 2 fix (flaky back link), 2026-12-10

**Verdict: approved.**

- **Root cause, confirmed:** the loading and not-found states returned different trees, so
  the back link remounted. In both the detail view and the form view, every state now returns
  the same wrapper `div` with `PageHeader` as its first child. React keeps the same `h1` and
  `BackLink` elements, and only the title and the body change. This also holds for loading to
  ready in the detail view, because both branches start with the same wrapper and
  `PageHeader`.
- **Headings and focus:**
  - There is still exactly one `h1` in every state: "Conta" while loading or in error, "Conta
    não encontrada" when not found, the account name when ready.
  - `useRouteFocus` focuses that `h1` after navigation, and since the element is no longer
    replaced, focus stays on it when the state changes.
  - The form view's back link goes to the account while loading or ready, and to the list
    when not found. That is correct, because there is no account to go back to.
  - `AccountNotFoundBody` keeps the description and the "Voltar para as contas" button.
- **Tests:**
  - The new unit test checks that the back link is the same element before and after the
    404. That is a real check in jsdom too: React's reconciliation doesn't depend on layout,
    and the old code returned a different component, so it would have failed. It wasn't
    captured red, which is accepted.
  - `navigation.spec.ts` still clicks the visible centre with the real mouse. `stableBox`
    only waits for two equal, non-null readings 100 ms apart, and throws if they never come,
    so the test's intent is unchanged. 20 repeats passed (120/120).
- **Nit (optional, existed before):** when the state turns to not found, the text of the
  focused `h1` changes without being announced. A polite announcement of "Conta não
  encontrada" from the not-found state would fix it.

**Commands I ran:** `pnpm test` passed 543. The staged rename from §11.6 is still in the
index, and nothing new is staged.

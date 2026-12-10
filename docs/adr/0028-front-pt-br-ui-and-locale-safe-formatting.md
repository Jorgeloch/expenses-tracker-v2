# 0028. Front UI in pt-BR through next-intl; money and dates formatted without floats or time-zone shifts

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
The users are Brazilian (BRL, "faturas"); code and docs are in English (directive 12). The
user wants the UI translatable from the start, with pt-BR as the only locale for now. Core
sends money as a decimal string with a dot (`"1234.56"`, ADR 0007), months as `YYYY-MM`,
dates as `YYYY-MM-DD` (UTC midnight in core) and error messages in English. Two classic front
bugs threaten correctness: parsing money into a JS `number` (binary floats), and parsing
`"2026-12-09"` with `new Date()` (read as UTC, shown as 08/12 in Brazil's UTC-3).

## Decision
- **next-intl, without locale routing.** One locale, `pt-BR`, configured in
  `src/i18n/request.ts` (`getRequestConfig` returns the locale, the time zone
  `America/Sao_Paulo` and the messages); `NextIntlClientProvider` in the root layout;
  `<html lang>` from the locale. URLs carry no locale segment; adding a locale later means a
  new `messages/<locale>.json`, a locale resolver (cookie or `Accept-Language`) and, only if
  wanted, locale routing.
- **Messages** live in `front/messages/pt-BR.json`, ICU syntax, namespaced by feature
  (`auth`, `shell`, `home`, `errors`, `validation`, …). Messages are typed (next-intl's
  `AppConfig` augmentation), so a missing key is a compile error. JSX never contains literal
  UI text; Views use `useTranslations('<namespace>')`.
- **Domain and application code are locale-free**: validation returns message **keys**
  (`validation.password.tooShort`), errors are `AppError` kinds, and the View translates them.
- **Core's English error messages are never shown**; errors are shown by `code` and context
  (e.g. 401 on login = `errors.invalidCredentials`), and a server 422 shows a generic message
  until core offers more detail (revisit at F3).
- **Money** (`shared/domain/money.ts`): a branded decimal string end to end. Parsing user input
  (`"1.234,56"`, `"1234,5"`, `"R$ 10"`) to `"1234.56"` and any arithmetic the front needs use
  integer cents in `bigint`, never `number`. Display uses `Intl.NumberFormat(locale,
  {style: 'currency', currency: 'BRL'})` fed the **string** (exact for decimal strings);
  next-intl's number formatter takes numbers, so it is not used for money.
- **Months and dates** (`year-month.ts`, `calendar-date.ts`): kept as their strings; built and
  formatted with `Date.UTC` and `timeZone: 'UTC'` only, taking the locale as a parameter.
  "Today" is computed in the configured time zone. `new Date("<date string>")` and local-time
  getters are banned in domain code.

## Alternatives considered
- **No i18n library, text in `messages.ts` modules** — the user chose i18n now.
- **next-intl with locale routing (`/pt-BR/...`)** — URL changes and redirects for one locale.
- **i18next/react-i18next** — next-intl is built for the App Router (Server Components,
  request config) and its typed messages.
- **Money as `number`** — rounding errors in sums and parsing.
- **A decimal library** — `bigint` cents cover parsing, sums and splits.

## Consequences
- One runtime dependency (`next-intl`); every View test renders inside an intl provider with
  the real pt-BR messages.
- Client-side validation duplicates core's rules; core stays authoritative.
- Reviews reject literal UI text in JSX, floats for money and local date parsing.

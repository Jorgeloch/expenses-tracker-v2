# 0033. Front forms with react-hook-form and zod schemas, owned by the ViewModel

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
Most screens to come are forms with rules (expenses with installments, recurrence rules,
person shares, tag rules). Validation must mirror core's rules on the client with translated
messages (ADR 0028), errors must be accessible (ADR 0030), and the MVVM layering (ADR 0017)
keeps logic out of Views. The user chose react-hook-form + zod.

## Decision
- **Schemas** are zod schemas in the feature's `domain/validation/<name>.schema.ts` (zod is a
  pure validation library, acceptable in the domain). They mirror core's rules and use message
  **keys** (`validation.password.tooShort`), never text. Their parsed output is the use case's
  input type (`z.infer`), and use cases re-validate with the same schema, so a use case is safe
  whoever calls it.
- **The ViewModel owns the form**: it calls `useForm({resolver: zodResolver(schema), mode:
  'onTouched'})`, maps server errors onto the form (`setError('root.server', …)` or a field
  when the error says which), runs the use case through a React Query mutation, and returns
  `{form, onSubmit, isSubmitting, formError}`. Views only bind fields (`Controller` around
  HeroUI inputs), translate keys with `useTranslations`, and render.
- **Accessible errors**: each field passes `isInvalid` and the translated `FieldError` to the
  HeroUI input (linked through `aria-describedby`); on a failed submit focus moves to an error
  summary (role `alert`) listing the errors as links to the fields (`shouldFocusError` off, the
  summary handles focus).
- zod is also used to parse API responses at the infrastructure boundary (ADR 0027).

## Alternatives considered
- **ViewModel state with hand-written validators** — fine for login, heavy for the expense
  and rule forms.
- **Formik, TanStack Form** — react-hook-form is the most common pairing with zod and has
  uncontrolled inputs (fewer renders on phones).
- **Schemas in presentation** — the use cases need them too.

## Consequences
- Runtime dependencies `react-hook-form`, `zod`, `@hookform/resolvers`.
- Every form has one schema file with tests of each rule, and its ViewModel test covers
  server-error mapping and the submit flow.

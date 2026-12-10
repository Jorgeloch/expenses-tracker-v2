# 0035. Front lists keep the page in the URL; mutations wait for core and invalidate

- **Status:** Accepted
- **Date:** 2026-12-10

## Context
Every core listing is paginated (ADR 0014), and F2 is the first front phase with lists and
writes. Every later phase (expenses, incomes, recurring, imports, tags, receivables) will copy
what F2 does. Many writes are decided by core, not the client:
- 409 on duplicate card digits;
- 409 on deleting an account that has expenses;
- 422 on rules the client can't see;
- shares and tag rules running on create.

Phones are the main target (ADR 0030), and screen-reader users must hear what happened.

## Decision
- **Pagination:** a shared `Pagination` component shows "Página anterior / Página X de Y /
  Próxima página" inside a `nav` labelled "Paginação", and is hidden when there is one page.
  - The page lives in the URL (`?page=`, or a named param when a screen has two lists).
  - `usePageParam` reads it, clamps invalid values to 1 and values above the last page to the
    last page (`router.replace`).
  - After deleting the last item of a page, the list goes back one page.
- **Mutations:** no optimistic updates. A mutation awaits core, then invalidates the affected
  React Query keys (each feature defines its keys in `presentation/query-keys.ts`), then
  navigates or closes its dialog, moves focus to a stable target and announces the result in
  the polite live region.
- **Deletes** always go through the shared `ConfirmDialog`:
  - role `alertdialog`, with initial focus on "Cancelar";
  - a destructive button that names the object;
  - server errors shown inside the dialog, which stays open.
- **Conflicts:** a 409 is translated into a feature-specific domain error in the use case
  (e.g. `AccountInUseError`), so ViewModels don't switch on HTTP statuses.

## Alternatives considered
- **Optimistic updates with rollback:** faster-looking, but most writes can be refused by
  core, and a rollback has to be undone visually and announced. The lists are small, so the
  latency saved is small too.
- **"Carregar mais" / infinite lists:** good for feeds, but the position is lost on reload
  and back, and the growing list is harder to follow with a screen reader. It can be adopted
  for one screen later (e.g. expenses) by superseding this ADR for that screen.
- **Page in component state:** lost on back and reload, and not shareable.

## Consequences
- Every list screen gets back, reload and deep-link support for its page for free.
- A write takes one round trip before the UI changes; pending buttons cover the wait.
- Query keys must be defined per feature and invalidated precisely; ViewModel tests check
  which keys a mutation invalidates.

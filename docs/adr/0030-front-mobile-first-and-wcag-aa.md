# 0030. Front is mobile first and meets WCAG 2.2 AA, checked by automated tests

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
The user will mostly use the app on a phone and requires real support for assistive
technologies (screen readers, keyboard, zoom). Retrofitting either into finished screens is
expensive: layout, navigation and component choices all depend on it. The front-end agent
file now makes both a requirement ("Mobile first and accessible").

## Decision
- **Mobile first.** Every screen is designed at ~360px wide first and enhanced at `sm`/`md`/
  `lg`. No horizontal scrolling at 320px CSS width (WCAG reflow); touch targets at least
  44×44px; on small screens lists are cards/stacked rows, never wide tables (tables only from
  `md` up, through one shared responsive list component).
- **Navigation.** Phones: a top bar (page title, account menu) and a bottom navigation bar
  with at most 5 destinations (the rest under "Mais"). From `lg`: a left sidebar with the same
  destinations. One navigation config feeds both.
- **WCAG 2.2 AA.** Landmarks (`header`, `nav`, `main`), a skip link, one `h1` per page;
  visible labels; field errors linked with `aria-describedby` and a form-level error summary
  that receives focus on a failed submit; visible focus ring; focus moved to the page `h1` on
  route changes and restored when dialogs close; 4.5:1 contrast in every theme; colour never
  the only signal (signs, icons with text); one polite live region for toasts and async
  status; `prefers-reduced-motion` respected; `lang="pt-BR"`; money and dates rendered as
  text screen readers read correctly (`R$ 1.234,56`, `9 de dezembro de 2026` where context
  needs it). HeroUI (React Aria) components are used as they are; custom ARIA only where HTML
  can't express it.
- **Checked by tests.** Every Playwright spec runs in two projects, mobile (Pixel 7 class,
  ~412px) and desktop (1280px), and every screen gets an axe check (`@axe-core/playwright`,
  WCAG 2.0/2.1/2.2 A and AA tags) with zero violations allowed. Component tests query by role
  and accessible name only (`getByRole`, `getByLabelText`); test IDs are not used. A keyboard
  path test covers each form.

## Alternatives considered
- **Desktop first, responsive later** — the main use is on the phone; tables and sidebars
  designed for desktop don't shrink well.
- **Manual accessibility review only** — regressions go unnoticed between reviews; axe
  catches the mechanical part (contrast, names, roles), and manual checks (screen reader,
  zoom) stay in the tester's exploratory pass.
- **A hamburger drawer as the only mobile navigation** — hides the main destinations behind
  a tap; a bottom bar keeps them one tap away.

## Consequences
- One dev dependency (`@axe-core/playwright`); every E2E spec runs twice (two viewports).
- Every new screen needs a mobile layout and an axe check to be done; reviews reject wide
  tables on mobile, icon-only buttons without names, colour-only signals and lost focus.
- The theme's colour tokens must keep 4.5:1 contrast in both themes (light and dark follow the
  system, with a toggle); axe runs in each theme.
- Forms (ADR 0033) link every zod error to its field and focus an error summary on a failed
  submit.

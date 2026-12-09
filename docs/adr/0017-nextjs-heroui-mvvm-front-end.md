# 0017. Front-end in Next.js + HeroUI with MVVM

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
The Angular 21 scaffold in `front/` was never developed. The user prefers Next.js with HeroUI
and an MVVM architecture consistent with the core's clean architecture.

## Decision
Replace `front/` with Next.js (App Router), TypeScript strict and pnpm; HeroUI v3 + Tailwind;
MVVM with clean architecture per feature (domain, application use cases, infrastructure API
repositories, presentation Views + ViewModel hooks); React Query for server state and Zustand
for client state; Vitest + Testing Library, and Playwright for E2E. The front codes against
core's OpenAPI doc and unwraps the envelope (0013) and pages (0014). Money stays a decimal
string (0007).

## Alternatives considered
- Keep Angular — the user's preference changed before any front code was written.

## Consequences
The replacement is the front-end developer's first planned feature, after the tags phase.
Until then, `front/` is the Angular scaffold and nothing depends on it.

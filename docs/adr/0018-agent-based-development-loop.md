# 0018. Development through four agents in a review/test loop

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
The project should be run more professionally: clear roles, design before code, test-first,
review, and independent testing.

## Decision
Four project subagents (`.claude/agents/`): `software-engineer` (opus; designs, writes plans and
ADRs, reviews diffs, never writes code), `backend-developer` and `frontend-developer` (sonnet;
implement test-first in their own areas) and `tester` (sonnet; runs every suite, E2E and
exploratory tests, writes nothing). The main session orchestrates the loop: design (user
approves) → build → SE review → tester → triage → repeat until the tester finds no failures;
then the user reviews and asks for the commit. All agents follow `.claude/AGENT_DIRECTIVES.md`
(SOLID and clean architecture, TDD, no change to existing tests without approval, no git
writes, privacy, ADRs, report format).

## Alternatives considered
- A single agent doing everything — no separation between design, implementation and
  verification.
- Review after testing — the user chose review first, so the tester exercises reviewed code.

## Consequences
More round trips per feature; every plan and decision is written down. Existing tests can't be
changed without the SE's (or, for sensitive cases, the user's) approval.

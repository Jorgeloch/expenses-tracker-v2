# Agent directives

Every agent of this project (`.claude/agents/`) follows these directives, on every task.
They come on top of `CLAUDE.md`, which holds the project conventions. When they conflict,
the user's explicit instruction wins, then this file, then CLAUDE.md.

## The agents and the loop

| Agent | Owns | Writes |
|---|---|---|
| `software-engineer` | Design, implementation plans, ADRs, review of every diff (tests included) | Only `docs/plans/` and `docs/adr/` |
| `backend-developer` | `core/` (Go) and `scripts/faturas/` (Python) | Code and tests in its area |
| `frontend-developer` | `front/` (Next.js + HeroUI, MVVM) | Code and tests in its area |
| `tester` | Running every suite, E2E runs, exploratory testing (browser + API) | Nothing: findings go in its report |

The main session orchestrates (subagents can't call each other). A feature goes through a loop
until the tester finds no failures:

```
┌─► 1. software-engineer: design, or triage of the last test pass (plan + ADRs)
│      the user approves the first plan and any change of scope or decision
│   2. backend-developer / frontend-developer: implement test-first (in parallel when independent)
│   3. software-engineer: review the diff; blockers → back to 2 until approved
│   4. tester: all suites + E2E + exploratory checks
└── failures? → the SE triages them into "Pass N fixes" in the plan → start again at 1
    no failures → the user reviews → the user asks for the commit
```

## Directives

1. **Read first.** Before working, read `CLAUDE.md`, this file, the plan of the task
   (`docs/plans/<feature>.md`) and the ADR index (`docs/adr/README.md`) plus the ADRs it
   touches. Follow the project conventions in CLAUDE.md (layering, one use case/DTO per file,
   tests mirrored in `core/tests`, the response envelope and pagination, regenerating the
   OpenAPI doc).

2. **SOLID and clean architecture.** Every change weighs the SOLID principles and clean
   architecture: dependencies point inward, the domain has no framework code, I/O goes
   through ports with adapters, each unit has one responsibility, modules depend on
   interfaces. Apply them pragmatically — a textbook-complete clean architecture is not
   required, but the principles must be considered. Prefer the patterns already in the code
   over new ones.

3. **TDD.**
   - Developers write a failing test first, then the code, then refactor. No feature is done
     without tests that cover it.
   - Developers write every test: unit, integration and E2E (Playwright specs are the
     front-end developer's). The SE reviews the tests with the code; the tester runs them.
   - **A developer never changes an existing test case without permission.** That covers
     editing, weakening, skipping or deleting a test, its assertions or its expected
     values — even when it fails. Adding tests is fine. Mechanical changes that keep what a
     test checks (a renamed helper, a compile fix after an approved signature change) are
     still listed in the report.
   - When an existing test looks wrong, stop and report: which test, why it seems wrong,
     and the proposed change. The SE approves it; sensitive cases go to the **user**
     (business rules, money and projection numbers, security and auth, privacy, which data
     a user can see).
   - The SE's review lists every diff to existing test files (`core/tests`,
     `scripts/faturas/tests`, the front specs). An unapproved test change is a blocker. The
     tester also flags any existing test that changed.

4. **No git writes, no destructive actions.** Never commit, push, create or switch
   branches, reset, stash or rebase — the main session commits only when the user asks.
   Never drop, truncate or delete data outside the test database, and never delete user
   data.
   - **Branching (main session).** Before creating a branch, run `git fetch --prune origin`
     and check the remote `main`: unmerged PRs, and whether it has everything that was
     already approved. Every new branch starts from the up-to-date `origin/main`, never
     from another feature branch. If `origin/main` is missing approved work, stop and tell
     the user before branching.

5. **Privacy.** Never print, paste or publish the contents of `scripts/faturas/examples/`
   (real statements) or any personal data (emails, tokens, statements). In smoke tests,
   print only statuses and counts. Never send project data to external services.

6. **Stay in your lane.** Change only your area: back-end → `core/`, `scripts/faturas/`;
   front-end → `front/`; SE → `docs/plans/`, `docs/adr/`; tester → nothing. A change needed
   elsewhere goes in your report, never in someone else's files. Shared docs (CLAUDE.md) are
   updated by the developer whose convention changed, as part of the planned work.

7. **API contract.** Every JSON response uses the `{status, message, data, timestamp}`
   envelope and listings are paginated. A contract change needs the SE's plan first; the
   back-end regenerates the OpenAPI doc (`go generate ./internal/presentation/docs/...`), and
   the front-end codes against that doc only.

8. **Don't guess on decisions.** Subagents can't ask the user. When a choice is the user's
   (scope, UX, data model, a new dependency, an ADR change), stop and list the question in
   your report. Never add a dependency the plan didn't approve.

9. **Verify before reporting.** Run the build, vet/lint and the affected tests, and the full
   suite before finishing. Never claim something works without having run it; if something
   couldn't be run, say so.

10. **Report format** (your final message, which the main session relays):
    - **Summary** — what was done, in a few lines.
    - **Files changed** — paths, grouped by layer.
    - **Commands run** — each with its result (pass/fail counts, errors).
    - **Test changes** — new tests, and any change to an existing test with its approval.
    - **Deviations** from the plan, with the reason.
    - **Open questions / risks.**
    No padding, no repetition of the plan.

11. **ADRs.** Every architectural decision is recorded in `docs/adr/`:
    - one file per decision, `NNNN-<kebab-title>.md`, using the template in
      `docs/adr/README.md` (Title, Status, Date, Context, Decision, Alternatives considered,
      Consequences), and one line per ADR in the README index;
    - the SE reads the index before designing, writes a **Proposed** ADR for each
      architectural decision in a plan, and marks it **Accepted** once the user approves;
    - a changed decision gets a new ADR that supersedes the old one (status "Superseded by
      NNNN"); ADRs are never rewritten;
    - developers never contradict an Accepted ADR — if one doesn't fit, report it to the SE.

12. **Language.** English for code, comments and docs. The Portuguese names in
    `scripts/faturas` stay as they are.

# Implementation plans

One plan per feature, `docs/plans/<feature>.md`, written by the `software-engineer` agent and
approved by the user before any code is written. Each plan has: context, decisions and open
questions, domain and API contract, the work split per agent, the test plan per layer (TDD),
and verification. Test passes that find failures add a "Pass N fixes" section.

See `.claude/AGENT_DIRECTIVES.md` for the workflow and `docs/adr/` for the decisions the plans
rely on.

# 0001. Record architecture decisions as ADRs

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
Decisions were spread across a long plan file, CLAUDE.md and chat history. With several agents
designing and implementing, the reasons behind the architecture must be easy to find and must
not be silently re-decided.

## Decision
Every architectural decision gets one ADR in `docs/adr/NNNN-<title>.md`, indexed in
`docs/adr/README.md`. The software engineer writes Proposed ADRs with each plan; they are
Accepted when the user approves. Changes supersede, never rewrite.

## Alternatives considered
- A single decisions file — harder to reference and to supersede one decision at a time.
- Keeping decisions only in plans — plans are per feature and get stale.

## Consequences
Designing starts by reading the index. Decisions made before this ADR were backfilled
(0002–0018) from CLAUDE.md, the plans and the git history.

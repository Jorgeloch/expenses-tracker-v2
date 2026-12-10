# 0012. Versioned HTTP API with its contract in docs/vN

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
The front-end and any future client need a reliable, documented contract that can't drift from
the code.

## Decision
Routes live under `/api/v1`. `presentation/docs/v1` holds one controller interface per file
with swag annotations (the contract); `presentation/api/v1` implements them. The OpenAPI doc is
generated (`go generate ./internal/presentation/docs/...`) and committed; `TestOpenAPIMatchesRoutes`
fails when the routes and the doc differ. Request/response bodies are the application DTOs. A
breaking version means `docs/v2` + `api/v2` side by side.

## Alternatives considered
- Hand-written OpenAPI — drifts.
- No versioning — breaking changes break clients.

## Consequences
Every contract change regenerates the doc. swag can't reference generic types, so pages are
documented through a mirror schema (0014).

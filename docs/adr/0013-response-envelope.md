# 0013. One response envelope for success and errors

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
Clients should handle every response the same way.

## Decision
Every JSON response is `{status: "success"|"error", message, data, timestamp}` (UTC). `message`
is the HTTP status text on success; errors carry `data: {code}` and domain errors map to
422/404/409/401/503 (anything else is a logged 500). Controllers write through
`shared.Respond`; the router's 404/405 use the envelope too. Not wrapped: 204s, SSE streams and
`/healthz`.

## Alternatives considered
- Bare payloads with a separate error shape — two code paths in every client.

## Consequences
Clients unwrap `data` everywhere. Swagger annotations compose the envelope
(`shared.Response{data=dto.X}`).

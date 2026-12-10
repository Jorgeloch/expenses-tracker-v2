# 0032. Web security: no CORS in core, layered CSRF defense in the BFF, security headers and CSP

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
With the BFF (ADR 0026) the browser only talks to the Next.js origin; core is reached
server-to-server. Core authenticates with the `Authorization` header only (no cookies), so it
is not exposed to CSRF, while the BFF authenticates with cookies, so it is. Core sends JSON
without `X-Content-Type-Options` or cache headers; financial data must not be cached or
framed, and the front must not run injected scripts.

## Decision
- **No CORS in core.** Core sends no `Access-Control-*` headers, so browsers refuse to let
  other origins read its responses or send it authenticated (preflighted) requests. Core is
  deployed on a private network/localhost, reachable only by the BFF. If a cross-origin client
  is ever needed, it gets an explicit allow-list (`CORS_ALLOWED_ORIGINS`, no wildcard, no
  credentials) through a new ADR.
- **Core hardening**: a middleware on every route adds `X-Content-Type-Options: nosniff`,
  `Referrer-Policy: no-referrer`, and on `/api/v1` also `Cache-Control: no-store`,
  `X-Frame-Options: DENY` and `Content-Security-Policy: default-src 'none';
  frame-ancestors 'none'` (not on the Swagger UI, which needs its scripts). JSON request bodies
  must be `application/json` (415 otherwise, a new `unsupported_media_type` code) and are
  capped at 1 MiB (413, `payload_too_large`); the invoice upload keeps its own limit. Swagger
  UI is off by default (`DOCS_ENABLED=false`; `.env.example` turns it on for development).
  The auth routes are rate-limited (ADR 0034).
- **CSRF in the BFF — three layers, no token state:**
  1. Cookies are `SameSite=Lax` (cross-site subrequests carry no session).
  2. Every non-GET/HEAD request to `/bff/*` must come from the app's own origin: `Origin`
     equal to `APP_ORIGIN` (default: the request's origin), or when `Origin` is absent,
     `Sec-Fetch-Site: same-origin`; neither → 403 `forbidden`.
  3. Every non-GET/HEAD request to `/bff/*` must carry `X-CSRF-Protection: 1`; a cross-origin
     page can only send a custom header after a CORS preflight, which the BFF never grants.
  GET/HEAD through the proxy only reach core's read-only GETs.
- **XSS in the front**: React escaping only; `dangerouslySetInnerHTML` banned by lint
  (`react/no-danger` as an error); links built from data only for internal paths; server
  messages never rendered (ADR 0028). A strict **CSP with a per-request nonce** is set in
  `proxy.ts`: `default-src 'self'; script-src 'self' 'nonce-<n>' 'strict-dynamic';
  style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self';
  connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self';
  frame-ancestors 'none'` (`'unsafe-eval'` added in development only). The nonce reaches
  Next.js and `next-themes`. Other headers from `next.config.ts`: `X-Content-Type-Options:
  nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `Permissions-Policy` denying
  camera/microphone/geolocation, `Strict-Transport-Security` in production.

## Alternatives considered
- **CORS allow-list in core now** — nothing calls core cross-origin; every allowed origin is
  attack surface.
- **Synchronizer or double-submit CSRF token** — state or a readable cookie to manage; Origin
  checking plus a required custom header and SameSite give the same protection for a
  same-origin JSON app (OWASP lists them as primary defenses).
- **CSP with `'unsafe-inline'` scripts or hashes** — weaker, or brittle with Next.js's inline
  bootstrapping; nonces force dynamic rendering, which per-user pages are anyway.

## Consequences
- The front's HTTP client always sends `X-CSRF-Protection: 1`; non-browser clients can't use
  the BFF without it (they should call core).
- Every page is dynamically rendered (nonce); static optimization is lost, acceptable for an
  authenticated app.
- Core's HTTP tests must send `Content-Type: application/json` with bodies (the test helper
  already does); a non-JSON body is now a 415 rather than a 400/422.

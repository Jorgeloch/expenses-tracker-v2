# 0026. The Next.js server is a BFF: httpOnly session cookies and a same-origin proxy to core

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
Core (ADR 0006, 0025, 0031) authenticates with a short-lived JWT access token sent as
`Authorization: Bearer <token>` on every authenticated route — the import progress stream
(`GET /imports/:id/events`) included — and a rotating opaque refresh token (ADR 0031). Core
has no CORS middleware, so a browser on another origin can't read its responses. The front
(ADR 0017) is a Next.js app with a server of its own. The tokens give full access to a user's
financial data, so they must never be readable by page scripts (an XSS would leak them).
`EventSource` can't send headers, so the stream needs `fetch` streaming either way.

## Decision
The browser never talks to core and never sees a token.

- **Session cookies.** Login and registration go to Next.js route handlers
  (`POST /bff/auth/login`, `POST /bff/auth/register`) that call core and store
  `et_access` (the JWT) and `et_refresh` (the refresh token) as `HttpOnly`, `SameSite=Lax`,
  `Path=/` cookies, `Secure` outside local development, each with `Max-Age` from the expiry
  core returns. They answer the envelope with the user only.
  `POST /bff/auth/logout` revokes the refresh token in core (`POST /auth/logout`) and deletes
  both cookies whatever core answers.
- **Proxy.** `/bff/core/<path>` (every method) forwards to `${CORE_API_URL}/api/v1/<path>` with
  the query string, the body as a stream, `Content-Type`/`Accept`, and the access token as
  bearer; it streams the response back unchanged (status, envelope, SSE). It refuses
  `auth/*` paths (404) so a token can never reach page scripts through it, refuses `.`/`..`
  segments, answers 401 itself when there is no session, and a 502 envelope
  (`code: bad_gateway`) when core is unreachable. It passes the request's abort signal, so a
  closed tab ends an SSE stream.
- **Transparent refresh.** Before forwarding, when the access cookie is missing or expires in
  less than 30 s and a refresh cookie exists, the BFF calls core's `POST /auth/refresh` and
  sets both new cookies on the response. A 401 from core on a GET/HEAD after no refresh in
  this request triggers one refresh and one retry; requests with a streamed body are never
  replayed (the proactive refresh covers them). A failed refresh deletes both cookies and
  answers 401. Refreshes are **single-flight per refresh token**: concurrent requests with the
  same refresh cookie await one call to core, and its result is kept in memory for 30 s so a
  request that left the browser with the old cookie just before the rotation gets the same new
  tokens instead of tripping core's reuse detection. SSE streams refresh before they start;
  core checks the token only when a stream opens.
- **CSRF and headers** are in ADR 0032 (Origin/`Sec-Fetch-Site` check, a required custom
  header, `SameSite=Lax`, CSP).
- **Route guard.** Next.js `proxy.ts` (Next 16's name for middleware) redirects page requests
  without `et_refresh` to `/login?next=<path>`. It only checks presence; validity is core's
  job, and a 401 from any proxied call ends the session in the client (redirect to
  `/login?reason=expired`).
- **No logging** of bodies, cookies or tokens in the BFF.
- The envelope (ADR 0013) is kept for everything the BFF answers itself, with codes that only
  the BFF produces: `forbidden` and `bad_gateway`.

## Alternatives considered
- **Browser calls core directly, tokens in `localStorage`** — any XSS reads them; needs CORS.
- **Browser calls core directly, access token in memory** — reloads need a refresh token
  the browser can send, i.e. a cookie set by core, so core would need cookie auth, CSRF
  protection and CORS with credentials.
- **Server Components/Server Actions calling core for every screen** — fights the MVVM
  ViewModels with React Query (ADR 0017); the proxy keeps the client-side data layer uniform.
- **Shared refresh cache (Redis) for several BFF instances** — not needed for one instance.

## Consequences
- Core needs no CORS and no cookie support; its contract stays the only contract.
- The front's HTTP client is same-origin (`/bff/core/...`) in the browser, tests and E2E.
- Every request makes an extra hop through the Next.js server; the BFF is security-critical
  server code that must be unit-tested and kept free of logging.
- **One BFF instance** (or sticky sessions) until the refresh single-flight moves to a shared
  store: two instances refreshing the same token at once would trip reuse detection and end
  the session.
- Large uploads (invoice PDFs) and long SSE streams go through the proxy; it streams, never
  buffers.

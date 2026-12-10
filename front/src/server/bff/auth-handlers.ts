import 'server-only';
import { errorResponse, successResponse } from './bff-envelope';
import { clientIp } from './client-ip';
import { createCoreAuthClient, type AuthCall } from './core-auth-client';
import { checkCsrf } from './csrf-guard';
import type { BffDeps } from './deps';
import {
  REFRESH_COOKIE,
  buildSessionCookies,
  deleteSessionCookies,
  readCookie,
  withCookies,
} from './session-cookies';

/** Auth bodies are tiny (credentials); anything bigger is refused before core sees it (R1). */
export const MAX_AUTH_BODY_BYTES = 16 * 1024;

/** Reads the body up to the cap; null when it is over it (declared or actual). */
async function readLimitedBody(request: Request): Promise<string | null> {
  const declared = Number(request.headers.get('content-length'));
  if (Number.isFinite(declared) && declared > MAX_AUTH_BODY_BYTES) return null;
  if (!request.body) return '';
  const reader = request.body.getReader();
  const chunks: Uint8Array[] = [];
  let total = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    total += value.byteLength;
    if (total > MAX_AUTH_BODY_BYTES) {
      await reader.cancel();
      return null;
    }
    chunks.push(value);
  }
  return Buffer.concat(chunks).toString('utf8');
}

type Operation = 'login' | 'register';

async function authenticate(
  operation: Operation,
  request: Request,
  deps: BffDeps,
): Promise<Response> {
  const denied = checkCsrf(request, { appOrigin: deps.config.appOrigin });
  if (denied) return denied;
  const client = createCoreAuthClient({ fetch: deps.fetch, config: deps.config });
  const body = await readLimitedBody(request);
  if (body === null) return errorResponse(413, 'payload_too_large', { now: deps.now() });
  let result: AuthCall;
  try {
    result = await client[operation](body, clientIp(request.headers, deps.config.clientIpHeader));
  } catch {
    return errorResponse(502, 'bad_gateway', { now: deps.now() });
  }
  if (result.kind === 'invalid') return errorResponse(502, 'bad_gateway', { now: deps.now() });
  if (result.kind === 'passthrough') {
    const headers = new Headers({
      'content-type': 'application/json',
      'cache-control': 'no-store',
    });
    if (result.retryAfter) headers.set('retry-after', result.retryAfter);
    return new Response(result.body, { status: result.status, headers });
  }
  // Tokens go to cookies only; the body carries the user and nothing else (ADR 0026).
  const response = successResponse(result.status, { user: result.user }, { now: deps.now() });
  return withCookies(
    response,
    buildSessionCookies(result.tokens, { secure: deps.config.cookieSecure, now: deps.now() }),
  );
}

export const handleLogin = (request: Request, deps: BffDeps) =>
  authenticate('login', request, deps);
export const handleRegister = (request: Request, deps: BffDeps) =>
  authenticate('register', request, deps);

export async function handleLogout(request: Request, deps: BffDeps): Promise<Response> {
  const denied = checkCsrf(request, { appOrigin: deps.config.appOrigin });
  if (denied) return denied;
  const refreshToken = readCookie(request, REFRESH_COOKIE);
  if (refreshToken) {
    deps.coordinator.forget(refreshToken);
    const client = createCoreAuthClient({ fetch: deps.fetch, config: deps.config });
    await client.logout(refreshToken, clientIp(request.headers, deps.config.clientIpHeader));
  }
  return withCookies(
    new Response(null, { status: 204, headers: { 'cache-control': 'no-store' } }),
    deleteSessionCookies({ secure: deps.config.cookieSecure }),
  );
}

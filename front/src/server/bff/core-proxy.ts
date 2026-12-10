import 'server-only';
import { errorResponse } from './bff-envelope';
import { clientIp, forwardedFor } from './client-ip';
import { checkCsrf } from './csrf-guard';
import type { BffDeps } from './deps';
import { ensureFreshSession, refreshSession, type SessionResult } from './session';
import { deleteSessionCookies, withCookies } from './session-cookies';

const FORWARDED_RESPONSE_HEADERS = [
  'content-type',
  'cache-control',
  'retry-after',
  'x-accel-buffering',
];

/**
 * Next decodes each path piece, so `auth%2Flogin` arrives as ONE segment `auth/login` and core
 * (which decodes the path again) would route it to its auth routes (B1). Refuse any segment that
 * could hide a separator, and any path that is, or starts with, `auth`.
 */
function validSegments(segments: string[]): boolean {
  if (segments.length === 0) return false;
  if (!segments.every((s) => s !== '' && s !== '.' && s !== '..' && !/[/\\%]/.test(s)))
    return false;
  const path = segments.join('/').toLowerCase();
  return path !== 'auth' && !path.startsWith('auth/');
}

function unauthorized(deps: BffDeps): Response {
  return withCookies(
    errorResponse(401, 'unauthorized', { now: deps.now() }),
    deleteSessionCookies({ secure: deps.config.cookieSecure }),
  );
}

function transient(
  session: Extract<SessionResult, { kind: 'transient' }>,
  deps: BffDeps,
): Response {
  const headers = session.retryAfter ? { 'retry-after': session.retryAfter } : undefined;
  const code = session.status === 429 ? 'too_many_requests' : 'bad_gateway';
  return errorResponse(session.status, code, { ...(headers ? { headers } : {}), now: deps.now() });
}

/** `/bff/core/*`: forwards to core with the session's bearer, refreshing transparently. */
export async function handleCoreProxy(
  request: Request,
  segments: string[],
  deps: BffDeps,
): Promise<Response> {
  const denied = checkCsrf(request, { appOrigin: deps.config.appOrigin });
  if (denied) return denied;
  if (!validSegments(segments)) return errorResponse(404, 'not_found', { now: deps.now() });

  const session = await ensureFreshSession(request, deps);
  if (session.kind === 'none' || session.kind === 'rejected') return unauthorized(deps);
  if (session.kind === 'transient') return transient(session, deps);

  const search = new URL(request.url).search;
  const target = `${deps.config.coreApiUrl}/api/v1/${segments.map(encodeURIComponent).join('/')}${search}`;
  const method = request.method.toUpperCase();
  const replayable = method === 'GET' || method === 'HEAD';
  const ip = clientIp(request.headers, deps.config.clientIpHeader);

  const forward = (accessToken: string): Promise<Response> => {
    const headers: Record<string, string> = {
      authorization: `Bearer ${accessToken}`,
      ...forwardedFor(ip),
    };
    for (const name of ['content-type', 'accept']) {
      const value = request.headers.get(name);
      if (value) headers[name] = value;
    }
    const init: RequestInit & { duplex?: 'half' } = {
      method,
      headers,
      signal: request.signal,
      redirect: 'manual',
      cache: 'no-store',
    };
    if (!replayable && request.body) {
      init.body = request.body;
      init.duplex = 'half';
    }
    return deps.fetch(target, init);
  };

  let cookies = session.setCookies;
  let upstream: Response;
  try {
    upstream = await forward(session.accessToken);
    if (upstream.status === 401) {
      await upstream.body?.cancel();
      if (!replayable || session.refreshed) return unauthorized(deps);
      const retried = await refreshSession(request, deps);
      if (retried.kind === 'transient') return transient(retried, deps);
      if (retried.kind !== 'ok') return unauthorized(deps);
      cookies = retried.setCookies;
      upstream = await forward(retried.accessToken);
      if (upstream.status === 401) {
        await upstream.body?.cancel();
        return unauthorized(deps);
      }
    }
  } catch {
    return errorResponse(502, 'bad_gateway', { now: deps.now() });
  }

  const headers = new Headers({ 'cache-control': 'no-store' });
  for (const name of FORWARDED_RESPONSE_HEADERS) {
    const value = upstream.headers.get(name);
    if (value) headers.set(name, value);
  }
  return withCookies(new Response(upstream.body, { status: upstream.status, headers }), cookies);
}

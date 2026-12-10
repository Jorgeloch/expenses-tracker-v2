// Core fixtures (plan section 7.2): shapes from ADR 0031 / plan 4.1. Once core's OpenAPI doc
// carries the refresh contract these are checked against the generated types.
import type { BffConfig } from '@/server/bff/bff-config';
import { createCoreAuthClient } from '@/server/bff/core-auth-client';
import {
  createRefreshCoordinator,
  type RefreshCoordinator,
} from '@/server/bff/refresh-coordinator';
import type { BffDeps } from '@/server/bff/deps';

export const NOW = new Date('2026-12-09T12:00:00Z');

export const config: BffConfig = {
  coreApiUrl: 'http://core.test',
  appOrigin: undefined,
  cookieSecure: true,
  clientIpHeader: 'x-forwarded-for',
};

function b64url(value: object): string {
  return Buffer.from(JSON.stringify(value)).toString('base64url');
}

export function makeJwt(expiresAt: Date): string {
  return `${b64url({ alg: 'HS256', typ: 'JWT' })}.${b64url({ exp: Math.floor(expiresAt.getTime() / 1000), sub: 'u1' })}.sig`;
}

export const user = { id: 'u1', name: 'Maria Silva', email: 'maria@example.test' };

export interface TokenSet {
  token: string;
  expiresAt: string;
  refreshToken: string;
  refreshExpiresAt: string;
}

export function tokenSet(label = 'a', accessTtlSeconds = 900): TokenSet {
  const expires = new Date(NOW.getTime() + accessTtlSeconds * 1000);
  return {
    token: makeJwt(expires),
    expiresAt: expires.toISOString(),
    refreshToken: `refresh-${label}`,
    refreshExpiresAt: new Date(NOW.getTime() + 86_400_000).toISOString(),
  };
}

export function envelope(data: unknown, status = 'success', message = 'OK') {
  return { status, message, data, timestamp: '2026-12-09T12:00:00Z' };
}

export function errorBody(code: string, message = 'error') {
  return envelope({ code }, 'error', message);
}

export function jsonResponse(status: number, body: unknown, headers: Record<string, string> = {}) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json', ...headers },
  });
}

export const loginSuccess = (label = 'a') =>
  jsonResponse(200, envelope({ ...tokenSet(label), user }));
export const registerSuccess = (label = 'a') =>
  jsonResponse(201, envelope({ ...tokenSet(label), user }, 'success', 'Created'));
export const refreshSuccess = (label = 'b') => jsonResponse(200, envelope(tokenSet(label)));
export const refreshRejected = () => jsonResponse(401, errorBody('unauthorized'));
export const refreshRateLimited = (seconds = 42) =>
  jsonResponse(429, errorBody('too_many_requests'), { 'retry-after': String(seconds) });
export const logoutNoContent = () => new Response(null, { status: 204 });

export interface RecordedCall {
  url: string;
  method: string;
  headers: Headers;
  body: string;
  signal: AbortSignal | null;
  init: RequestInit | undefined;
}

export type CoreHandler = (call: RecordedCall) => Response | Promise<Response>;

export function fakeCore(handler: CoreHandler) {
  const calls: RecordedCall[] = [];
  const fetchFake = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const request = new Request(input as string, init);
    const body = request.body ? await request.clone().text() : '';
    const call: RecordedCall = {
      url: request.url,
      method: request.method,
      headers: request.headers,
      body,
      signal: init?.signal ?? null,
      init,
    };
    calls.push(call);
    return handler(call);
  }) as typeof fetch;
  return { fetch: fetchFake, calls };
}

export function makeDeps(
  handler: CoreHandler,
  overrides: { now?: () => Date; config?: Partial<BffConfig> } = {},
): BffDeps & { calls: RecordedCall[]; coordinator: RefreshCoordinator } {
  const core = fakeCore(handler);
  const now = overrides.now ?? (() => NOW);
  const cfg = { ...config, ...overrides.config };
  const client = createCoreAuthClient({ fetch: core.fetch, config: cfg });
  const coordinator = createRefreshCoordinator({
    refresh: (token, ip) => client.refresh(token, ip),
    now,
  });
  return { fetch: core.fetch, config: cfg, now, coordinator, calls: core.calls };
}

export function browserRequest(
  path: string,
  init: RequestInit & { cookies?: Record<string, string> } = {},
): Request {
  const { cookies, headers, ...rest } = init;
  const h = new Headers(headers);
  if (cookies) {
    h.set(
      'cookie',
      Object.entries(cookies)
        .map(([k, v]) => `${k}=${v}`)
        .join('; '),
    );
  }
  const method = rest.method ?? 'GET';
  if (method !== 'GET' && method !== 'HEAD') {
    if (!h.has('origin')) h.set('origin', 'http://localhost:3000');
    if (!h.has('x-csrf-protection')) h.set('x-csrf-protection', '1');
  }
  return new Request(`http://localhost:3000${path}`, { ...rest, headers: h });
}

export function setCookies(response: Response): string[] {
  return response.headers.getSetCookie();
}

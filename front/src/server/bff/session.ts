import 'server-only';
import { clientIp } from './client-ip';
import type { BffDeps } from './deps';
import { ACCESS_COOKIE, REFRESH_COOKIE, buildSessionCookies, readCookie } from './session-cookies';

export type SessionResult =
  | { kind: 'ok'; accessToken: string; setCookies: string[]; refreshed: boolean }
  | { kind: 'none' }
  | { kind: 'rejected' }
  | { kind: 'transient'; status: number; retryAfter?: string };

const SKEW_MS = 30_000;

/** Reads the `exp` claim (ms) from a JWT payload; no verification (core verifies). */
export function jwtExpiry(token: string): number | undefined {
  const payload = token.split('.')[1];
  if (!payload) return undefined;
  try {
    const exp = JSON.parse(Buffer.from(payload, 'base64url').toString('utf8')).exp;
    return typeof exp === 'number' ? exp * 1000 : undefined;
  } catch {
    return undefined;
  }
}

export async function refreshSession(request: Request, deps: BffDeps): Promise<SessionResult> {
  const refreshToken = readCookie(request, REFRESH_COOKIE);
  if (!refreshToken) return { kind: 'none' };
  const outcome = await deps.coordinator.refresh(
    refreshToken,
    clientIp(request.headers, deps.config.clientIpHeader),
  );
  if (outcome.kind === 'ok') {
    return {
      kind: 'ok',
      accessToken: outcome.tokens.accessToken,
      setCookies: buildSessionCookies(outcome.tokens, {
        secure: deps.config.cookieSecure,
        now: deps.now(),
      }),
      refreshed: true,
    };
  }
  return outcome;
}

/** The access token to use and the cookies to set: refreshed transparently when needed. */
export async function ensureFreshSession(request: Request, deps: BffDeps): Promise<SessionResult> {
  const refreshToken = readCookie(request, REFRESH_COOKIE);
  if (!refreshToken) return { kind: 'none' };
  const access = readCookie(request, ACCESS_COOKIE);
  if (access) {
    const expiry = jwtExpiry(access);
    if (expiry !== undefined && expiry - deps.now().getTime() > SKEW_MS) {
      return { kind: 'ok', accessToken: access, setCookies: [], refreshed: false };
    }
  }
  return refreshSession(request, deps);
}

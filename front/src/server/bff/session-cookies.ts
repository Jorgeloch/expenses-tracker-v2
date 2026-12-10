import 'server-only';

export const ACCESS_COOKIE = 'et_access';
export const REFRESH_COOKIE = 'et_refresh';

export interface SessionTokens {
  accessToken: string;
  accessExpiresAt: string;
  refreshToken: string;
  refreshExpiresAt: string;
}

function cookie(name: string, value: string, maxAge: number, secure: boolean): string {
  return [
    `${name}=${encodeURIComponent(value)}`,
    'Path=/',
    `Max-Age=${maxAge}`,
    'HttpOnly',
    'SameSite=Lax',
    ...(secure ? ['Secure'] : []),
  ].join('; ');
}

function secondsUntil(expiresAt: string, now: Date): number {
  const ms = Date.parse(expiresAt) - now.getTime();
  return Number.isFinite(ms) ? Math.max(0, Math.floor(ms / 1000)) : 0;
}

/** `Set-Cookie` values for a session: [access, refresh]. */
export function buildSessionCookies(
  tokens: SessionTokens,
  options: { secure: boolean; now: Date },
): string[] {
  return [
    cookie(
      ACCESS_COOKIE,
      tokens.accessToken,
      secondsUntil(tokens.accessExpiresAt, options.now),
      options.secure,
    ),
    cookie(
      REFRESH_COOKIE,
      tokens.refreshToken,
      secondsUntil(tokens.refreshExpiresAt, options.now),
      options.secure,
    ),
  ];
}

export function deleteSessionCookies(options: { secure: boolean }): string[] {
  return [
    cookie(ACCESS_COOKIE, '', 0, options.secure),
    cookie(REFRESH_COOKIE, '', 0, options.secure),
  ];
}

export function readCookie(request: Request, name: string): string | undefined {
  const header = request.headers.get('cookie');
  if (!header) return undefined;
  for (const part of header.split(';')) {
    const index = part.indexOf('=');
    if (index < 0) continue;
    if (part.slice(0, index).trim() === name) {
      const raw = part.slice(index + 1).trim();
      try {
        return decodeURIComponent(raw);
      } catch {
        return raw;
      }
    }
  }
  return undefined;
}

export function withCookies(response: Response, cookies: string[]): Response {
  for (const value of cookies) response.headers.append('set-cookie', value);
  return response;
}

import 'server-only';

export interface BffConfig {
  /** Base URL of core, server-to-server only. */
  coreApiUrl: string;
  /** Public origin used by the CSRF check; undefined = the request's own origin. */
  appOrigin: string | undefined;
  cookieSecure: boolean;
  /**
   * Header carrying the client address, set by the reverse proxy in front of this app
   * (ADR 0034): `x-forwarded-for` (right-most entry) or e.g. `x-real-ip`.
   */
  clientIpHeader: string;
}

export function readBffConfig(env: Record<string, string | undefined> = process.env): BffConfig {
  return {
    coreApiUrl: (env.CORE_API_URL || 'http://localhost:8080').replace(/\/+$/, ''),
    appOrigin: env.APP_ORIGIN ? env.APP_ORIGIN.replace(/\/+$/, '') : undefined,
    cookieSecure: env.SESSION_COOKIE_SECURE !== 'false',
    clientIpHeader: (env.CLIENT_IP_HEADER || 'x-forwarded-for').trim().toLowerCase(),
  };
}

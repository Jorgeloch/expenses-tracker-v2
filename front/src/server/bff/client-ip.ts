import 'server-only';

const DEFAULT_HEADER = 'x-forwarded-for';

/**
 * ADR 0034: the client address is the right-most entry of the configured header
 * (`CLIENT_IP_HEADER`, default `X-Forwarded-For`), which the reverse proxy in front of the app
 * sets or appends — never an entry the browser could have written first. Next's own server only
 * fills `X-Forwarded-For` when it is absent, so the app must run behind a proxy that overwrites
 * it (or sets the header named by `CLIENT_IP_HEADER`).
 */
export function clientIp(
  headers: Headers,
  headerName: string = DEFAULT_HEADER,
): string | undefined {
  const name = headerName.toLowerCase();
  const value = headers.get(name);
  if (value) {
    const entries = value
      .split(',')
      .map((entry) => entry.trim())
      .filter(Boolean);
    const last = entries[entries.length - 1];
    if (last) return last;
  }
  if (name !== DEFAULT_HEADER) return undefined;
  const real = headers.get('x-real-ip')?.trim();
  return real || undefined;
}

export function forwardedFor(ip: string | undefined): Record<string, string> {
  return ip ? { 'x-forwarded-for': ip } : {};
}

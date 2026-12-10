// @vitest-environment node
import { describe, expect, it } from 'vitest';
import {
  ACCESS_COOKIE,
  REFRESH_COOKIE,
  buildSessionCookies,
  deleteSessionCookies,
  readCookie,
} from '@/server/bff/session-cookies';
import { NOW } from './fixtures/core-auth';

const tokens = {
  accessToken: 'access-value',
  accessExpiresAt: '2026-12-09T12:15:00Z',
  refreshToken: 'refresh-value',
  refreshExpiresAt: '2026-12-10T12:00:00Z',
};

describe('session cookies', () => {
  it('sets both cookies HttpOnly, SameSite=Lax, Path=/, with Max-Age from the expiries', () => {
    const [access, refresh] = buildSessionCookies(tokens, { secure: true, now: NOW });
    expect(access).toContain(`${ACCESS_COOKIE}=access-value`);
    expect(access).toContain('Max-Age=900');
    expect(refresh).toContain(`${REFRESH_COOKIE}=refresh-value`);
    expect(refresh).toContain('Max-Age=86400');
    for (const cookie of [access, refresh]) {
      expect(cookie).toContain('HttpOnly');
      expect(cookie).toContain('SameSite=Lax');
      expect(cookie).toContain('Path=/');
      expect(cookie).toContain('Secure');
    }
  });
  it('omits Secure when disabled', () => {
    const cookies = buildSessionCookies(tokens, { secure: false, now: NOW });
    for (const cookie of cookies) expect(cookie).not.toContain('Secure');
  });
  it('never gives a negative Max-Age', () => {
    const [access] = buildSessionCookies(
      { ...tokens, accessExpiresAt: '2020-01-01T00:00:00Z' },
      { secure: true, now: NOW },
    );
    expect(access).toContain('Max-Age=0');
  });
  it('deletes both cookies', () => {
    const cookies = deleteSessionCookies({ secure: true });
    expect(cookies).toHaveLength(2);
    for (const cookie of cookies) {
      expect(cookie).toContain('Max-Age=0');
      expect(cookie).toContain('HttpOnly');
      expect(cookie).toContain('Path=/');
    }
    expect(cookies.join(';')).toContain(ACCESS_COOKIE);
    expect(cookies.join(';')).toContain(REFRESH_COOKIE);
  });
  it('reads a cookie from the request', () => {
    const request = new Request('http://x.test', {
      headers: { cookie: 'a=1; et_refresh=abc%20d; b=2' },
    });
    expect(readCookie(request, 'et_refresh')).toBe('abc d');
    expect(readCookie(request, 'missing')).toBeUndefined();
  });
});

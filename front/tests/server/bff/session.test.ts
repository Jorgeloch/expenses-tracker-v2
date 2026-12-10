// @vitest-environment node
import { describe, expect, it } from 'vitest';
import { ensureFreshSession } from '@/server/bff/session';
import { ACCESS_COOKIE, REFRESH_COOKIE } from '@/server/bff/session-cookies';
import {
  NOW,
  browserRequest,
  makeDeps,
  makeJwt,
  refreshRateLimited,
  refreshRejected,
  refreshSuccess,
} from './fixtures/core-auth';

const access = (seconds: number) => makeJwt(new Date(NOW.getTime() + seconds * 1000));

describe('ensureFreshSession', () => {
  it('uses a fresh access token without calling core', async () => {
    const deps = makeDeps(() => refreshSuccess());
    const token = access(600);
    const result = await ensureFreshSession(
      browserRequest('/bff/core/me', {
        cookies: { [ACCESS_COOKIE]: token, [REFRESH_COOKIE]: 'r1' },
      }),
      deps,
    );
    expect(result).toMatchObject({ kind: 'ok', accessToken: token, setCookies: [] });
    expect(deps.calls).toHaveLength(0);
  });
  it('refreshes when the access token is about to expire (< 30 s)', async () => {
    const deps = makeDeps(() => refreshSuccess('new'));
    const result = await ensureFreshSession(
      browserRequest('/bff/core/me', {
        cookies: { [ACCESS_COOKIE]: access(10), [REFRESH_COOKIE]: 'r1' },
      }),
      deps,
    );
    expect(result.kind).toBe('ok');
    if (result.kind === 'ok') {
      expect(result.setCookies).toHaveLength(2);
      expect(result.refreshed).toBe(true);
    }
    expect(deps.calls).toHaveLength(1);
    expect(JSON.parse(deps.calls[0]!.body)).toEqual({ refreshToken: 'r1' });
    expect(deps.calls[0]!.url).toBe('http://core.test/api/v1/auth/refresh');
  });
  it('refreshes when the access cookie is missing', async () => {
    const deps = makeDeps(() => refreshSuccess());
    const result = await ensureFreshSession(
      browserRequest('/bff/core/me', { cookies: { [REFRESH_COOKIE]: 'r1' } }),
      deps,
    );
    expect(result.kind).toBe('ok');
  });
  it('refreshes when the access cookie is garbage', async () => {
    const deps = makeDeps(() => refreshSuccess());
    const result = await ensureFreshSession(
      browserRequest('/bff/core/me', {
        cookies: { [ACCESS_COOKIE]: 'garbage', [REFRESH_COOKIE]: 'r1' },
      }),
      deps,
    );
    expect(result.kind).toBe('ok');
  });
  it('has no session without a refresh cookie', async () => {
    const deps = makeDeps(() => refreshSuccess());
    const result = await ensureFreshSession(
      browserRequest('/bff/core/me', { cookies: { [ACCESS_COOKIE]: access(600) } }),
      deps,
    );
    expect(result.kind).toBe('none');
    expect(deps.calls).toHaveLength(0);
  });
  it('reports a rejected refresh', async () => {
    const deps = makeDeps(() => refreshRejected());
    const result = await ensureFreshSession(
      browserRequest('/bff/core/me', { cookies: { [REFRESH_COOKIE]: 'r1' } }),
      deps,
    );
    expect(result.kind).toBe('rejected');
  });
  it('treats 429 as transient and keeps Retry-After', async () => {
    const deps = makeDeps(() => refreshRateLimited(42));
    const result = await ensureFreshSession(
      browserRequest('/bff/core/me', { cookies: { [REFRESH_COOKIE]: 'r1' } }),
      deps,
    );
    expect(result).toEqual({ kind: 'transient', status: 429, retryAfter: '42' });
  });
  it('treats a 5xx or a network failure as transient 502', async () => {
    const deps5xx = makeDeps(() => new Response('x', { status: 500 }));
    const down = makeDeps(() => {
      throw new TypeError('fetch failed');
    });
    for (const deps of [deps5xx, down]) {
      const result = await ensureFreshSession(
        browserRequest('/bff/core/me', { cookies: { [REFRESH_COOKIE]: 'r1' } }),
        deps,
      );
      expect(result).toMatchObject({ kind: 'transient', status: 502 });
    }
  });
  it('sends the right-most X-Forwarded-For entry to core', async () => {
    const deps = makeDeps(() => refreshSuccess());
    await ensureFreshSession(
      browserRequest('/bff/core/me', {
        cookies: { [REFRESH_COOKIE]: 'r1' },
        headers: { 'x-forwarded-for': '6.6.6.6, 203.0.113.9' },
      }),
      deps,
    );
    expect(deps.calls[0]!.headers.get('x-forwarded-for')).toBe('203.0.113.9');
  });
});

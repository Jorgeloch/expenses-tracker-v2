// @vitest-environment node
import { describe, expect, it, vi } from 'vitest';
import { handleLogin, handleLogout, handleRegister } from '@/server/bff/auth-handlers';
import { ACCESS_COOKIE, REFRESH_COOKIE } from '@/server/bff/session-cookies';
import {
  browserRequest,
  envelope,
  errorBody,
  jsonResponse,
  loginSuccess,
  logoutNoContent,
  makeDeps,
  registerSuccess,
  setCookies,
  tokenSet,
  user,
} from './fixtures/core-auth';

const credentials = JSON.stringify({ email: 'maria@example.test', password: 'secret-pass' });
const post = (path: string, extra: RequestInit & { cookies?: Record<string, string> } = {}) =>
  browserRequest(path, {
    method: 'POST',
    body: credentials,
    headers: { 'content-type': 'application/json', ...(extra.headers as object) },
    ...(extra.cookies ? { cookies: extra.cookies } : {}),
  });

describe.each([
  ['login', handleLogin, loginSuccess, 200],
  ['register', handleRegister, registerSuccess, 201],
] as const)('%s handler', (name, handler, success, status) => {
  it('sets both httpOnly cookies and answers with the user only, no token anywhere', async () => {
    const deps = makeDeps(() => success());
    const response = await handler(post(`/bff/auth/${name}`), deps);
    expect(response.status).toBe(status);
    const text = await response.text();
    const body = JSON.parse(text);
    expect(body.status).toBe('success');
    expect(body.data).toEqual({ user });
    const set = setCookies(response);
    expect(set).toHaveLength(2);
    expect(set.find((c) => c.startsWith(`${ACCESS_COOKIE}=`))).toContain('HttpOnly');
    expect(set.find((c) => c.startsWith(`${REFRESH_COOKIE}=`))).toContain('HttpOnly');
    const tokens = tokenSet('a');
    expect(text).not.toContain(tokens.token);
    expect(text).not.toContain(tokens.refreshToken);
    expect(text).not.toMatch(/token/i);
  });
  it('forwards the JSON body and the client ip to core', async () => {
    const deps = makeDeps(() => success());
    await handler(
      post(`/bff/auth/${name}`, { headers: { 'x-forwarded-for': '6.6.6.6, 203.0.113.9' } }),
      deps,
    );
    expect(deps.calls).toHaveLength(1);
    expect(deps.calls[0]!.url).toBe(`http://core.test/api/v1/auth/${name}`);
    expect(deps.calls[0]!.body).toBe(credentials);
    expect(deps.calls[0]!.headers.get('x-forwarded-for')).toBe('203.0.113.9');
    expect(deps.calls[0]!.headers.get('content-type')).toBe('application/json');
  });
  it.each([
    [401, 'unauthorized', undefined],
    [409, 'conflict', undefined],
    [422, 'validation_error', undefined],
    [429, 'too_many_requests', '42'],
  ])('passes a core %s through with no cookie', async (code, errorCode, retryAfter) => {
    const deps = makeDeps(() =>
      jsonResponse(code, errorBody(errorCode), retryAfter ? { 'retry-after': retryAfter } : {}),
    );
    const response = await handler(post(`/bff/auth/${name}`), deps);
    expect(response.status).toBe(code);
    expect((await response.json()).data.code).toBe(errorCode);
    expect(setCookies(response)).toEqual([]);
    expect(response.headers.get('retry-after')).toBe(retryAfter ?? null);
  });
  it('answers 502 when core is unreachable', async () => {
    const deps = makeDeps(() => {
      throw new TypeError('fetch failed');
    });
    const response = await handler(post(`/bff/auth/${name}`), deps);
    expect(response.status).toBe(502);
    expect((await response.json()).data.code).toBe('bad_gateway');
    expect(setCookies(response)).toEqual([]);
  });
  it('answers 502 when core succeeds with a body that is not a session', async () => {
    const deps = makeDeps(() => jsonResponse(200, envelope({ user })));
    const response = await handler(post(`/bff/auth/${name}`), deps);
    expect(response.status).toBe(502);
    expect(setCookies(response)).toEqual([]);
  });
  it('rejects a CSRF failure with 403 and does not call core', async () => {
    const deps = makeDeps(() => success());
    const response = await handler(
      post(`/bff/auth/${name}`, { headers: { origin: 'https://evil.example' } }),
      deps,
    );
    expect(response.status).toBe(403);
    expect(deps.calls).toHaveLength(0);
  });
});

describe('logout handler', () => {
  const logout = (cookies?: Record<string, string>) =>
    browserRequest('/bff/auth/logout', { method: 'POST', ...(cookies ? { cookies } : {}) });

  it('revokes the refresh token in core and deletes both cookies', async () => {
    const deps = makeDeps(() => logoutNoContent());
    const response = await handleLogout(
      logout({ [REFRESH_COOKIE]: 'r-1', [ACCESS_COOKIE]: 'a' }),
      deps,
    );
    expect(response.status).toBe(204);
    expect(deps.calls).toHaveLength(1);
    expect(deps.calls[0]!.url).toBe('http://core.test/api/v1/auth/logout');
    expect(JSON.parse(deps.calls[0]!.body)).toEqual({ refreshToken: 'r-1' });
    const set = setCookies(response);
    expect(set).toHaveLength(2);
    for (const cookie of set) expect(cookie).toContain('Max-Age=0');
  });
  it.each([
    ['core error', () => jsonResponse(500, errorBody('internal_error'))],
    [
      'unreachable core',
      () => {
        throw new TypeError('fetch failed');
      },
    ],
  ])('deletes the cookies even on %s', async (_label, handler) => {
    const deps = makeDeps(handler);
    const response = await handleLogout(logout({ [REFRESH_COOKIE]: 'r-1' }), deps);
    expect(response.status).toBe(204);
    expect(setCookies(response)).toHaveLength(2);
  });
  it('does not call core without a refresh cookie, but still clears', async () => {
    const deps = makeDeps(() => logoutNoContent());
    const response = await handleLogout(logout(), deps);
    expect(response.status).toBe(204);
    expect(deps.calls).toHaveLength(0);
    expect(setCookies(response)).toHaveLength(2);
  });
  it('is CSRF guarded', async () => {
    const deps = makeDeps(() => logoutNoContent());
    const response = await handleLogout(
      browserRequest('/bff/auth/logout', {
        method: 'POST',
        headers: { origin: 'https://evil.example' },
        cookies: { [REFRESH_COOKIE]: 'r-1' },
      }),
      deps,
    );
    expect(response.status).toBe(403);
    expect(deps.calls).toHaveLength(0);
  });
});

describe('auth body limits (R1)', () => {
  const big = 'x'.repeat(16 * 1024 + 1);
  it.each([
    ['login', handleLogin],
    ['register', handleRegister],
  ] as const)(
    '%s answers 413 for a Content-Length over 16 KiB without calling core',
    async (name, handler) => {
      const deps = makeDeps(() => loginSuccess());
      const response = await handler(
        browserRequest(`/bff/auth/${name}`, {
          method: 'POST',
          body: big,
          headers: { 'content-type': 'application/json' },
        }),
        deps,
      );
      expect(response.status).toBe(413);
      expect((await response.json()).data.code).toBe('payload_too_large');
      expect(deps.calls).toHaveLength(0);
    },
  );
  it('caps a chunked body that lies about (or omits) its length', async () => {
    const deps = makeDeps(() => loginSuccess());
    const chunk = new TextEncoder().encode('y'.repeat(4096));
    let sent = 0;
    const stream = new ReadableStream<Uint8Array>({
      pull(controller) {
        if (sent >= 64) return controller.close();
        sent += 1;
        controller.enqueue(chunk);
      },
    });
    const request = new Request('http://localhost:3000/bff/auth/login', {
      method: 'POST',
      body: stream,
      headers: {
        origin: 'http://localhost:3000',
        'x-csrf-protection': '1',
        'content-type': 'application/json',
      },
      duplex: 'half',
    } as RequestInit);
    const response = await handleLogin(request, deps);
    expect(response.status).toBe(413);
    expect(sent).toBeLessThan(64);
    expect(deps.calls).toHaveLength(0);
  });
  it('still accepts a normal body', async () => {
    const deps = makeDeps(() => loginSuccess());
    const response = await handleLogin(
      browserRequest('/bff/auth/login', { method: 'POST', body: credentials }),
      deps,
    );
    expect(response.status).toBe(200);
  });
});

describe('logout evicts the cached refresh result (N1)', () => {
  it('calls coordinator.forget with the refresh token', async () => {
    const deps = makeDeps(() => logoutNoContent());
    const forget = vi.spyOn(deps.coordinator, 'forget');
    await handleLogout(
      browserRequest('/bff/auth/logout', { method: 'POST', cookies: { [REFRESH_COOKIE]: 'r-1' } }),
      deps,
    );
    expect(forget).toHaveBeenCalledWith('r-1');
  });
});

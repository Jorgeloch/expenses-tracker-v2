// @vitest-environment node
import { describe, expect, it } from 'vitest';
import { handleCoreProxy } from '@/server/bff/core-proxy';
import { ACCESS_COOKIE, REFRESH_COOKIE } from '@/server/bff/session-cookies';
import {
  NOW,
  browserRequest,
  envelope,
  errorBody,
  jsonResponse,
  makeDeps,
  makeJwt,
  refreshRateLimited,
  refreshRejected,
  refreshSuccess,
  setCookies,
  tokenSet,
  user,
  type RecordedCall,
} from './fixtures/core-auth';

const fresh = makeJwt(new Date(NOW.getTime() + 600_000));
const expired = makeJwt(new Date(NOW.getTime() - 60_000));
const session = { [ACCESS_COOKIE]: fresh, [REFRESH_COOKIE]: 'r1' };
const isRefresh = (call: RecordedCall) => call.url.endsWith('/auth/refresh');
const meOk = () => jsonResponse(200, envelope(user));

describe('core proxy', () => {
  it('maps path and query to core, encoding the segments', async () => {
    const deps = makeDeps(meOk);
    await handleCoreProxy(
      browserRequest('/bff/core/bank-accounts/x?page=2&pageSize=50', { cookies: session }),
      ['bank-accounts', 'a b', 'ç'],
      deps,
    );
    expect(deps.calls[0]!.url).toBe(
      'http://core.test/api/v1/bank-accounts/a%20b/%C3%A7?page=2&pageSize=50',
    );
  });
  it.each([
    [['auth', 'login']],
    [['AUTH', 'refresh']],
    [['me', '..', 'auth']],
    [['.']],
    [['me', '']],
    [[]],
  ])('refuses %j with 404 without calling core', async (segments) => {
    const deps = makeDeps(meOk);
    const response = await handleCoreProxy(
      browserRequest('/bff/core/x', { cookies: session }),
      segments,
      deps,
    );
    expect(response.status).toBe(404);
    expect((await response.json()).data.code).toBe('not_found');
    expect(deps.calls).toHaveLength(0);
  });
  it.each([
    [['auth/login']],
    [['AUTH/refresh']],
    [['x/../auth/login']],
    [['me\\x']],
    [['auth%2Flogin']],
    [['me%2e%2e']],
    [['Auth', 'login']],
  ])(
    'refuses the encoded or smuggled path %j with 404 without calling core (B1)',
    async (segments) => {
      const deps = makeDeps(meOk);
      const response = await handleCoreProxy(
        browserRequest('/bff/core/x', { cookies: session }),
        segments,
        deps,
      );
      expect(response.status).toBe(404);
      expect(deps.calls).toHaveLength(0);
    },
  );
  it('answers 401 and deletes the cookies without a session', async () => {
    const deps = makeDeps(meOk);
    const response = await handleCoreProxy(browserRequest('/bff/core/me'), ['me'], deps);
    expect(response.status).toBe(401);
    expect((await response.json()).data.code).toBe('unauthorized');
    expect(setCookies(response)).toHaveLength(2);
    expect(deps.calls).toHaveLength(0);
  });
  it('answers 401 and deletes the cookies when the refresh is rejected', async () => {
    const deps = makeDeps(refreshRejected);
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', {
        cookies: { [ACCESS_COOKIE]: expired, [REFRESH_COOKIE]: 'r1' },
      }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(401);
    for (const c of setCookies(response)) expect(c).toContain('Max-Age=0');
    expect(setCookies(response)).toHaveLength(2);
  });
  it('keeps the cookies when the refresh is rate limited, passing 429 and Retry-After', async () => {
    const deps = makeDeps(() => refreshRateLimited(42));
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', { cookies: { [REFRESH_COOKIE]: 'r1' } }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(429);
    expect(response.headers.get('retry-after')).toBe('42');
    expect(setCookies(response)).toEqual([]);
  });
  it('answers 502 and keeps the cookies when refresh hits a core failure', async () => {
    const deps = makeDeps(() => new Response('x', { status: 500 }));
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', { cookies: { [REFRESH_COOKIE]: 'r1' } }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(502);
    expect(setCookies(response)).toEqual([]);
  });
  it('sends the session bearer, never the browser Cookie/Authorization or other headers', async () => {
    const deps = makeDeps(meOk);
    await handleCoreProxy(
      browserRequest('/bff/core/me', {
        cookies: session,
        headers: {
          authorization: 'Bearer attacker',
          accept: 'application/json',
          'x-evil': '1',
          'x-forwarded-for': '6.6.6.6, 203.0.113.9',
        },
      }),
      ['me'],
      deps,
    );
    const headers = deps.calls[0]!.headers;
    expect(headers.get('authorization')).toBe(`Bearer ${fresh}`);
    expect(headers.get('cookie')).toBeNull();
    expect(headers.get('x-evil')).toBeNull();
    expect(headers.get('accept')).toBe('application/json');
    expect(headers.get('x-forwarded-for')).toBe('203.0.113.9');
  });
  it('refreshes proactively and sets the new cookies on the response', async () => {
    const deps = makeDeps((call) => (isRefresh(call) ? refreshSuccess('new') : meOk()));
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', {
        cookies: { [ACCESS_COOKIE]: expired, [REFRESH_COOKIE]: 'r1' },
      }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(200);
    expect(setCookies(response)).toHaveLength(2);
    const upstream = deps.calls.find((c) => !isRefresh(c))!;
    expect(upstream.headers.get('authorization')).toBe(`Bearer ${tokenSet('new').token}`);
  });
  it('on a core 401 for GET refreshes once and retries', async () => {
    let meCalls = 0;
    const deps = makeDeps((call) => {
      if (isRefresh(call)) return refreshSuccess('new');
      meCalls += 1;
      return meCalls === 1 ? jsonResponse(401, errorBody('unauthorized')) : meOk();
    });
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', { cookies: session }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(200);
    expect(deps.calls.filter(isRefresh)).toHaveLength(1);
    expect(meCalls).toBe(2);
    expect(setCookies(response)).toHaveLength(2);
  });
  it('ends the session when the retry is still 401', async () => {
    const deps = makeDeps((call) =>
      isRefresh(call) ? refreshSuccess('new') : jsonResponse(401, errorBody('unauthorized')),
    );
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', { cookies: session }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(401);
    expect(deps.calls.filter(isRefresh)).toHaveLength(1);
    const set = setCookies(response);
    expect(set.filter((c) => c.includes('Max-Age=0'))).toHaveLength(2);
    expect(set.some((c) => c.includes(tokenSet('new').refreshToken))).toBe(false);
  });
  it('does not refresh again after a proactive refresh', async () => {
    const deps = makeDeps((call) =>
      isRefresh(call) ? refreshSuccess('new') : jsonResponse(401, errorBody('unauthorized')),
    );
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', {
        cookies: { [ACCESS_COOKIE]: expired, [REFRESH_COOKIE]: 'r1' },
      }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(401);
    expect(deps.calls.filter(isRefresh)).toHaveLength(1);
    expect(deps.calls.filter((c) => !isRefresh(c))).toHaveLength(1);
  });
  it('does not retry a POST on core 401: 401 to the client and cookies deleted', async () => {
    const deps = makeDeps(() => jsonResponse(401, errorBody('unauthorized')));
    const response = await handleCoreProxy(
      browserRequest('/bff/core/expenses', { method: 'POST', body: '{}', cookies: session }),
      ['expenses'],
      deps,
    );
    expect(response.status).toBe(401);
    expect(deps.calls).toHaveLength(1);
    expect(setCookies(response)).toHaveLength(2);
  });
  it('keeps the streamed body and the multipart content type', async () => {
    const deps = makeDeps(() => jsonResponse(202, envelope({ id: 'i1' })));
    const form = new FormData();
    form.set('file', new Blob(['%PDF-1.4 data'], { type: 'application/pdf' }), 'a.pdf');
    const response = await handleCoreProxy(
      browserRequest('/bff/core/bank-accounts/x/invoices', {
        method: 'POST',
        body: form,
        cookies: session,
      }),
      ['bank-accounts', 'x', 'invoices'],
      deps,
    );
    expect(response.status).toBe(202);
    const call = deps.calls[0]!;
    expect(call.headers.get('content-type')).toMatch(/^multipart\/form-data; boundary=/);
    expect(call.body).toContain('%PDF-1.4 data');
    expect((call.init as { duplex?: string }).duplex).toBe('half');
    expect(call.init?.redirect).toBe('manual');
  });
  it('streams the response before upstream closes (SSE)', async () => {
    const encoder = new TextEncoder();
    const deps = makeDeps(
      () =>
        new Response(
          new ReadableStream({
            start(controller) {
              controller.enqueue(encoder.encode('event: status\ndata: {}\n\n'));
              // never closes
            },
          }),
          {
            headers: {
              'content-type': 'text/event-stream',
              'cache-control': 'no-cache',
              'x-accel-buffering': 'no',
            },
          },
        ),
    );
    const response = await handleCoreProxy(
      browserRequest('/bff/core/imports/i1/events', { cookies: session }),
      ['imports', 'i1', 'events'],
      deps,
    );
    expect(response.headers.get('content-type')).toBe('text/event-stream');
    expect(response.headers.get('x-accel-buffering')).toBe('no');
    const reader = response.body!.getReader();
    const chunk = await reader.read();
    expect(new TextDecoder().decode(chunk.value)).toContain('event: status');
    await reader.cancel();
  });
  it('answers 502 bad_gateway when core is unreachable', async () => {
    const deps = makeDeps(() => {
      throw new TypeError('fetch failed');
    });
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', { cookies: session }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(502);
    expect((await response.json()).data.code).toBe('bad_gateway');
  });
  it('passes the abort signal to core', async () => {
    const deps = makeDeps(meOk);
    const controller = new AbortController();
    await handleCoreProxy(
      browserRequest('/bff/core/me', { cookies: session, signal: controller.signal }),
      ['me'],
      deps,
    );
    expect(deps.calls[0]!.init?.signal).toBeDefined();
    expect(deps.calls[0]!.init?.signal).not.toBeNull();
  });
  it('passes status, body and the allowed headers, but never a Set-Cookie from core', async () => {
    const deps = makeDeps(() =>
      jsonResponse(422, errorBody('validation_error'), {
        'retry-after': '3',
        'set-cookie': 'evil=1',
        'x-secret': 'no',
      }),
    );
    const response = await handleCoreProxy(
      browserRequest('/bff/core/me', { cookies: session }),
      ['me'],
      deps,
    );
    expect(response.status).toBe(422);
    expect((await response.json()).data.code).toBe('validation_error');
    expect(response.headers.get('retry-after')).toBe('3');
    expect(response.headers.get('x-secret')).toBeNull();
    expect(setCookies(response)).toEqual([]);
  });
  it('passes a 204 with no body', async () => {
    const deps = makeDeps(() => new Response(null, { status: 204 }));
    const response = await handleCoreProxy(
      browserRequest('/bff/core/expenses/e1', { method: 'DELETE', cookies: session }),
      ['expenses', 'e1'],
      deps,
    );
    expect(response.status).toBe(204);
  });
  it.each([
    ['POST', { origin: 'https://evil.example' }, false],
    ['DELETE', {}, true],
  ])('guards %s against CSRF before anything else', async (method, headers, dropHeader) => {
    const deps = makeDeps(meOk);
    const request = browserRequest('/bff/core/me', { method, cookies: session, headers });
    if (dropHeader) request.headers.delete('x-csrf-protection');
    const response = await handleCoreProxy(request, ['me'], deps);
    expect(response.status).toBe(403);
    expect(deps.calls).toHaveLength(0);
  });
});

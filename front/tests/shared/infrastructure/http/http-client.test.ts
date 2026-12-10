import { describe, expect, it, vi } from 'vitest';
import { z } from 'zod';
import { FetchHttpClient } from '@/shared/infrastructure/http/http-client';

const envelope = (data: unknown, status = 'success') => ({
  status,
  message: 'OK',
  data,
  timestamp: '2026-12-09T12:00:00Z',
});
const json = (status: number, body: unknown, headers: Record<string, string> = {}) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json', ...headers },
  });

function setup(response: Response | (() => Response | Promise<Response>)) {
  const fetchMock = vi.fn(
    async (...args: [string, RequestInit?]) => (
      void args,
      typeof response === 'function' ? response() : response
    ),
  );
  return {
    client: new FetchHttpClient('/bff/core', fetchMock as unknown as typeof fetch),
    fetchMock,
  };
}
const call = (fetchMock: ReturnType<typeof setup>['fetchMock']) => {
  const [url, init] = fetchMock.mock.calls[0]!;
  return { url, init: init as RequestInit, headers: new Headers((init as RequestInit).headers) };
};

const thing = z.object({ id: z.string() });

describe('FetchHttpClient', () => {
  it('builds the URL with the query, skipping undefined', async () => {
    const { client, fetchMock } = setup(json(200, envelope({ id: 'a' })));
    await client.get('/things', thing, { query: { page: 2, name: 'a b', skip: undefined } });
    expect(call(fetchMock).url).toBe('/bff/core/things?page=2&name=a+b');
  });
  it('returns the parsed data of the envelope', async () => {
    const { client } = setup(json(200, envelope({ id: 'a' })));
    expect(await client.get('/things/a', thing)).toEqual({ id: 'a' });
  });
  it('sends JSON bodies, same-origin credentials, and the CSRF header on unsafe methods only', async () => {
    const { client, fetchMock } = setup(() => json(200, envelope({ id: 'a' })));
    await client.post('/things', thing, { n: 1 });
    const post = call(fetchMock);
    expect(post.init.method).toBe('POST');
    expect(post.init.body).toBe('{"n":1}');
    expect(post.init.credentials).toBe('same-origin');
    expect(post.headers.get('content-type')).toBe('application/json');
    expect(post.headers.get('x-csrf-protection')).toBe('1');

    fetchMock.mockClear();
    await client.get('/things/a', thing);
    expect(call(fetchMock).headers.get('x-csrf-protection')).toBeNull();
    for (const method of ['put', 'patch', 'delete'] as const) {
      fetchMock.mockClear();
      await (client[method] as (p: string, s: typeof thing, b?: unknown) => Promise<unknown>)(
        '/things/a',
        thing,
        {},
      );
      expect(call(fetchMock).headers.get('x-csrf-protection')).toBe('1');
    }
  });
  it('returns undefined for a 204 without parsing', async () => {
    const { client } = setup(new Response(null, { status: 204 }));
    expect(await client.delete('/things/a', z.void())).toBeUndefined();
  });
  it('throws NetworkError when fetch fails', async () => {
    const { client } = setup(() => {
      throw new TypeError('failed');
    });
    await expect(client.get('/things', thing)).rejects.toMatchObject({ kind: 'network' });
  });
  it('maps error statuses with the credentials context', async () => {
    const { client } = setup(json(401, envelope({ code: 'unauthorized' }, 'error')));
    await expect(
      client.post('/auth/login', thing, {}, { context: 'credentials' }),
    ).rejects.toMatchObject({
      kind: 'invalid_credentials',
    });
    const other = setup(json(401, envelope({ code: 'unauthorized' }, 'error')));
    await expect(other.client.get('/me', thing)).rejects.toMatchObject({ kind: 'session_expired' });
  });
  it('maps 429 with Retry-After', async () => {
    const { client } = setup(
      json(429, envelope({ code: 'too_many_requests' }, 'error'), { 'retry-after': '30' }),
    );
    await expect(client.get('/x', thing)).rejects.toMatchObject({
      kind: 'rate_limited',
      retryAfter: 30,
    });
  });
  it('throws UnexpectedResponseError for a non-JSON body or a failed parse', async () => {
    const html = setup(new Response('<html>', { status: 200 }));
    await expect(html.client.get('/x', thing)).rejects.toMatchObject({ kind: 'unexpected' });
    const wrong = setup(json(200, envelope({ id: 5 })));
    await expect(wrong.client.get('/x', thing)).rejects.toMatchObject({ kind: 'unexpected' });
    const noEnvelope = setup(json(200, { id: 'a' }));
    await expect(noEnvelope.client.get('/x', thing)).rejects.toMatchObject({ kind: 'unexpected' });
  });
  it('maps an error with a non-JSON body to unexpected', async () => {
    const { client } = setup(new Response('<html>', { status: 500 }));
    await expect(client.get('/x', thing)).rejects.toMatchObject({ kind: 'unexpected' });
  });
});

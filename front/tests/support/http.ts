import { vi } from 'vitest';
import { FetchHttpClient } from '@/shared/infrastructure/http/http-client';

export const envelope = (data: unknown, status = 'success') => ({
  status,
  message: 'm',
  data,
  timestamp: 't',
});

export const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

export const pageOf = (items: unknown[], extra: Record<string, number> = {}) => ({
  items,
  page: 1,
  pageSize: 20,
  totalItems: items.length,
  totalPages: 1,
  ...extra,
});

/** A real FetchHttpClient over a fake `fetch`, so tests see the URL, method and body sent. */
export function fakeHttp(response: () => Response) {
  const fetchMock = vi.fn(async (...args: [string, RequestInit?]) => (void args, response()));
  const http = new FetchHttpClient('/bff', fetchMock as unknown as typeof fetch);
  const lastCall = () => {
    const [url, init] = fetchMock.mock.calls.at(-1)!;
    return {
      url,
      method: init?.method,
      body: init?.body ? (JSON.parse(init.body as string) as unknown) : undefined,
    };
  };
  return { http, fetchMock, lastCall };
}

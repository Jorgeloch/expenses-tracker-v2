import type { z } from 'zod';
import { NetworkError, UnexpectedResponseError } from '@/shared/domain/app-error';
import { envelopeSchema } from '../api/envelope.schema';
import { toAppError } from './to-app-error';

export interface RequestOptions {
  query?: Record<string, string | number | boolean | undefined>;
  /** `credentials`: a 401 means wrong credentials, not an expired session. */
  context?: 'credentials';
  signal?: AbortSignal;
}

export interface HttpClient {
  get<T>(path: string, schema: z.ZodType<T>, options?: RequestOptions): Promise<T>;
  post<T>(path: string, schema: z.ZodType<T>, body?: unknown, options?: RequestOptions): Promise<T>;
  put<T>(path: string, schema: z.ZodType<T>, body?: unknown, options?: RequestOptions): Promise<T>;
  patch<T>(
    path: string,
    schema: z.ZodType<T>,
    body?: unknown,
    options?: RequestOptions,
  ): Promise<T>;
  delete<T>(
    path: string,
    schema: z.ZodType<T>,
    body?: unknown,
    options?: RequestOptions,
  ): Promise<T>;
}

type Method = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

/** Same-origin client of the BFF: unwraps the envelope, parses with zod, maps errors. */
export class FetchHttpClient implements HttpClient {
  constructor(
    private readonly baseUrl: string,
    private readonly fetchImpl: typeof fetch = (...args) => fetch(...args),
  ) {}

  get<T>(path: string, schema: z.ZodType<T>, options?: RequestOptions) {
    return this.request('GET', path, schema, undefined, options);
  }
  post<T>(path: string, schema: z.ZodType<T>, body?: unknown, options?: RequestOptions) {
    return this.request('POST', path, schema, body, options);
  }
  put<T>(path: string, schema: z.ZodType<T>, body?: unknown, options?: RequestOptions) {
    return this.request('PUT', path, schema, body, options);
  }
  patch<T>(path: string, schema: z.ZodType<T>, body?: unknown, options?: RequestOptions) {
    return this.request('PATCH', path, schema, body, options);
  }
  delete<T>(path: string, schema: z.ZodType<T>, body?: unknown, options?: RequestOptions) {
    return this.request('DELETE', path, schema, body, options);
  }

  private url(path: string, query: RequestOptions['query']): string {
    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(query ?? {})) {
      if (value !== undefined) params.set(key, String(value));
    }
    const search = params.toString();
    return `${this.baseUrl}${path}${search ? `?${search}` : ''}`;
  }

  private async request<T>(
    method: Method,
    path: string,
    schema: z.ZodType<T>,
    body: unknown,
    options: RequestOptions = {},
  ): Promise<T> {
    const headers: Record<string, string> = { accept: 'application/json' };
    if (method !== 'GET') headers['x-csrf-protection'] = '1';
    const init: RequestInit = { method, headers, credentials: 'same-origin' };
    if (body !== undefined) {
      headers['content-type'] = 'application/json';
      init.body = JSON.stringify(body);
    }
    if (options.signal) init.signal = options.signal;

    let response: Response;
    try {
      response = await this.fetchImpl(this.url(path, options.query), init);
    } catch {
      throw new NetworkError();
    }

    if (response.status === 204) return undefined as T;

    let payload: unknown;
    try {
      payload = await response.json();
    } catch {
      if (!response.ok)
        throw toAppError(
          { status: response.status, headers: response.headers, body: null },
          options.context,
        );
      throw new UnexpectedResponseError('response is not JSON');
    }
    if (!response.ok) {
      throw toAppError(
        { status: response.status, headers: response.headers, body: payload },
        options.context,
      );
    }
    const parsed = envelopeSchema(schema).safeParse(payload);
    if (!parsed.success) throw new UnexpectedResponseError('response does not match its schema');
    return parsed.data.data as T;
  }
}

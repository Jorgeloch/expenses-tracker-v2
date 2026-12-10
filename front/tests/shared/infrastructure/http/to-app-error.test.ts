import { describe, expect, it } from 'vitest';
import { toAppError } from '@/shared/infrastructure/http/to-app-error';

const make = (
  status: number,
  code?: string,
  headers: Record<string, string> = {},
  context?: 'credentials',
) =>
  toAppError(
    {
      status,
      headers: new Headers(headers),
      body: {
        status: 'error',
        message: 'English text',
        data: code ? { code } : {},
        timestamp: 't',
      },
    },
    context,
  );

describe('toAppError', () => {
  it.each([
    [422, 'validation', 'validation_error'],
    [400, 'validation', 'bad_request'],
    [413, 'validation', 'payload_too_large'],
    [415, 'validation', 'unsupported_media_type'],
    [404, 'not_found', 'not_found'],
    [409, 'conflict', 'conflict'],
    [403, 'forbidden', 'forbidden'],
    [500, 'unexpected', 'internal_error'],
    [418, 'unexpected', undefined],
  ])('maps %s to %s', (status, kind, code) => {
    expect(make(status, code).kind).toBe(kind);
  });
  it('maps 401 by context', () => {
    expect(make(401, 'unauthorized').kind).toBe('session_expired');
    expect(make(401, 'unauthorized', {}, 'credentials').kind).toBe('invalid_credentials');
  });
  it('maps 503 and 502 to unavailable with retryAfter', () => {
    const unavailable = make(503, 'unavailable', { 'retry-after': '7' });
    expect(unavailable.kind).toBe('unavailable');
    expect((unavailable as { retryAfter?: number }).retryAfter).toBe(7);
    expect(make(502, 'bad_gateway').kind).toBe('unavailable');
  });
  it('maps 429 to rate_limited with retryAfter from the header', () => {
    const error = make(429, 'too_many_requests', { 'retry-after': '90' });
    expect(error.kind).toBe('rate_limited');
    expect((error as unknown as { retryAfter: number }).retryAfter).toBe(90);
  });
  it('falls back to a default wait when Retry-After is missing or bad', () => {
    expect(
      (make(429, 'too_many_requests') as unknown as { retryAfter: number }).retryAfter,
    ).toBeGreaterThan(0);
    expect(
      (
        make(429, 'too_many_requests', { 'retry-after': 'soon' }) as unknown as {
          retryAfter: number;
        }
      ).retryAfter,
    ).toBeGreaterThan(0);
  });
  it('keeps the server message for debugging and survives a non-envelope body', () => {
    expect(make(422, 'validation_error').message).toBe('English text');
    const odd = toAppError({ status: 500, headers: new Headers(), body: '<html>' });
    expect(odd.kind).toBe('unexpected');
  });
});

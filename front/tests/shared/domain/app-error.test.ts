import { describe, expect, it } from 'vitest';
import {
  ConflictError,
  ForbiddenError,
  InvalidCredentialsError,
  NetworkError,
  NotFoundError,
  RateLimitedError,
  SessionExpiredError,
  UnavailableError,
  UnexpectedResponseError,
  ValidationError,
  isAppError,
} from '@/shared/domain/app-error';

describe('AppError', () => {
  it('has a kind per class and is an Error', () => {
    const cases = [
      [new ValidationError('x'), 'validation'],
      [new NotFoundError('x'), 'not_found'],
      [new ConflictError('x'), 'conflict'],
      [new SessionExpiredError(), 'session_expired'],
      [new InvalidCredentialsError(), 'invalid_credentials'],
      [new UnavailableError(), 'unavailable'],
      [new RateLimitedError(30), 'rate_limited'],
      [new ForbiddenError(), 'forbidden'],
      [new NetworkError(), 'network'],
      [new UnexpectedResponseError(), 'unexpected'],
    ] as const;
    for (const [error, kind] of cases) {
      expect(error).toBeInstanceOf(Error);
      expect(error.kind).toBe(kind);
      expect(isAppError(error)).toBe(true);
    }
    expect(isAppError(new Error('x'))).toBe(false);
  });
  it('carries retryAfter and keeps the server message for debugging', () => {
    expect(new RateLimitedError(30).retryAfter).toBe(30);
    expect(new UnavailableError(5).retryAfter).toBe(5);
    expect(new ValidationError('boom').message).toBe('boom');
  });
});

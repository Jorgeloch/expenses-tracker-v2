import { describe, expect, it, vi } from 'vitest';
import {
  ConflictError,
  InvalidCredentialsError,
  NetworkError,
  RateLimitedError,
  ValidationError,
} from '@/shared/domain/app-error';
import { mapServerError } from '@/shared/presentation/forms/map-server-error';

describe('mapServerError', () => {
  it('maps a kind to a root error', () => {
    const setError = vi.fn();
    expect(mapServerError(new InvalidCredentialsError(), { setError })).toEqual({
      key: 'errors.invalidCredentials',
    });
    expect(mapServerError(new ValidationError(), { setError })).toEqual({
      key: 'errors.validation',
    });
    expect(mapServerError(new NetworkError(), { setError })).toEqual({ key: 'errors.network' });
    expect(mapServerError(new Error('x'), { setError })).toEqual({ key: 'errors.unexpected' });
    expect(setError).not.toHaveBeenCalled();
  });
  it('puts a configured kind on a field and returns no root error', () => {
    const setError = vi.fn();
    const result = mapServerError(new ConflictError(), {
      setError,
      fields: { conflict: { field: 'email', key: 'errors.emailTaken' } },
    });
    expect(result).toBeNull();
    expect(setError).toHaveBeenCalledWith('email', {
      type: 'server',
      message: 'errors.emailTaken',
    });
  });
  it('turns a 429 wait into minutes (rounded up) and keeps the seconds', () => {
    const setError = vi.fn();
    expect(mapServerError(new RateLimitedError(90), { setError })).toEqual({
      key: 'errors.tooManyAttempts',
      values: { minutes: 2 },
      retryAfter: 90,
    });
    expect(mapServerError(new RateLimitedError(30), { setError })).toMatchObject({
      values: { minutes: 1 },
    });
    expect(mapServerError(new RateLimitedError(60), { setError })).toMatchObject({
      values: { minutes: 1 },
    });
  });
});

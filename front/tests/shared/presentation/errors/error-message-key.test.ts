import { describe, expect, it } from 'vitest';
import messages from '@messages/pt-BR.json';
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
} from '@/shared/domain/app-error';
import { errorMessageKey } from '@/shared/presentation/errors/error-message-key';

const lookup = (key: string) =>
  key
    .split('.')
    .reduce<unknown>(
      (node, part) => (node as Record<string, unknown> | undefined)?.[part],
      messages,
    );

describe('errorMessageKey', () => {
  const errors = [
    new ValidationError(),
    new NotFoundError(),
    new ConflictError(),
    new SessionExpiredError(),
    new InvalidCredentialsError(),
    new UnavailableError(),
    new RateLimitedError(30),
    new ForbiddenError(),
    new NetworkError(),
    new UnexpectedResponseError(),
  ];
  it.each(errors.map((e) => [e.kind, e] as const))('has an existing key for %s', (_kind, error) => {
    const key = errorMessageKey(error);
    expect(key.startsWith('errors.')).toBe(true);
    expect(typeof lookup(key)).toBe('string');
  });
  it('uses distinct keys for the kinds users must tell apart', () => {
    expect(errorMessageKey(new InvalidCredentialsError())).toBe('errors.invalidCredentials');
    expect(errorMessageKey(new RateLimitedError(1))).toBe('errors.tooManyAttempts');
    expect(errorMessageKey(new ValidationError())).toBe('errors.validation');
  });
  it('applies overrides by kind', () => {
    expect(errorMessageKey(new ConflictError(), { conflict: 'errors.emailTaken' })).toBe(
      'errors.emailTaken',
    );
    expect(errorMessageKey(new NotFoundError(), { conflict: 'errors.emailTaken' })).toBe(
      'errors.notFound',
    );
  });
  it('falls back to unexpected for a non-AppError', () => {
    expect(errorMessageKey(new Error('x'))).toBe('errors.unexpected');
  });
});

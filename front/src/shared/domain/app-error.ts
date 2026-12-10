export type AppErrorKind =
  | 'validation'
  | 'not_found'
  | 'conflict'
  | 'session_expired'
  | 'invalid_credentials'
  | 'unavailable'
  | 'rate_limited'
  | 'forbidden'
  | 'network'
  | 'unexpected';

/** The server message is kept for debugging only; it is never shown (ADR 0028). */
export abstract class AppError extends Error {
  abstract readonly kind: AppErrorKind;
  constructor(message = '') {
    super(message);
    this.name = new.target.name;
  }
}

export class ValidationError extends AppError {
  readonly kind = 'validation';
}
export class NotFoundError extends AppError {
  readonly kind = 'not_found';
}
export class ConflictError extends AppError {
  readonly kind = 'conflict';
}
export class SessionExpiredError extends AppError {
  readonly kind = 'session_expired';
}
export class InvalidCredentialsError extends AppError {
  readonly kind = 'invalid_credentials';
}
export class UnavailableError extends AppError {
  readonly kind = 'unavailable';
  constructor(
    readonly retryAfter?: number,
    message = '',
  ) {
    super(message);
  }
}
export class RateLimitedError extends AppError {
  readonly kind = 'rate_limited';
  constructor(
    readonly retryAfter: number,
    message = '',
  ) {
    super(message);
  }
}
export class ForbiddenError extends AppError {
  readonly kind = 'forbidden';
}
export class NetworkError extends AppError {
  readonly kind = 'network';
}
export class UnexpectedResponseError extends AppError {
  readonly kind = 'unexpected';
}

export function isAppError(value: unknown): value is AppError {
  return value instanceof AppError;
}

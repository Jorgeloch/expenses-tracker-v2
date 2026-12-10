import {
  ConflictError,
  ForbiddenError,
  InvalidCredentialsError,
  NotFoundError,
  RateLimitedError,
  SessionExpiredError,
  UnavailableError,
  UnexpectedResponseError,
  ValidationError,
  type AppError,
} from '@/shared/domain/app-error';
import { errorEnvelopeSchema } from '../api/envelope.schema';

export interface ErrorResponseParts {
  status: number;
  headers: Headers;
  body: unknown;
}

const DEFAULT_RETRY_AFTER_SECONDS = 60;

function retryAfterSeconds(headers: Headers): number | undefined {
  const seconds = Number.parseInt(headers.get('retry-after') ?? '', 10);
  return Number.isFinite(seconds) && seconds > 0 ? seconds : undefined;
}

/** Maps an HTTP error to an AppError by status (ADR 0028: the server message is never shown). */
export function toAppError(response: ErrorResponseParts, context?: 'credentials'): AppError {
  const parsed = errorEnvelopeSchema.safeParse(response.body);
  const message = parsed.success ? (parsed.data.message ?? '') : '';
  switch (response.status) {
    case 400:
    case 413:
    case 415:
    case 422:
      return new ValidationError(message);
    case 401:
      return context === 'credentials'
        ? new InvalidCredentialsError(message)
        : new SessionExpiredError(message);
    case 403:
      return new ForbiddenError(message);
    case 404:
      return new NotFoundError(message);
    case 409:
      return new ConflictError(message);
    case 429:
      return new RateLimitedError(
        retryAfterSeconds(response.headers) ?? DEFAULT_RETRY_AFTER_SECONDS,
        message,
      );
    case 502:
    case 503:
      return new UnavailableError(retryAfterSeconds(response.headers), message);
    default:
      return new UnexpectedResponseError(message);
  }
}

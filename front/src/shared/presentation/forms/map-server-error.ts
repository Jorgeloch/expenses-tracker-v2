import { RateLimitedError, isAppError, type AppErrorKind } from '@/shared/domain/app-error';
import { errorMessageKey } from '../errors/error-message-key';

export interface ServerError {
  key: string;
  values?: { minutes: number };
  /** Seconds to wait (429): the submit stays disabled until then. */
  retryAfter?: number;
}

export interface MapServerErrorOptions {
  setError: (field: never, error: { type: 'server'; message: string }) => void;
  /** Kinds that belong to one field instead of the form (e.g. 409 on register → email). */
  fields?: Partial<Record<AppErrorKind, { field: string; key: string }>>;
}

/** Puts a server error on a field, or returns the root error the form should show. */
export function mapServerError(error: unknown, options: MapServerErrorOptions): ServerError | null {
  if (isAppError(error)) {
    const target = options.fields?.[error.kind];
    if (target) {
      options.setError(target.field as never, { type: 'server', message: target.key });
      return null;
    }
  }
  if (error instanceof RateLimitedError) {
    return {
      key: errorMessageKey(error),
      values: { minutes: Math.max(1, Math.ceil(error.retryAfter / 60)) },
      retryAfter: error.retryAfter,
    };
  }
  return { key: errorMessageKey(error) };
}

import { isAppError, type AppErrorKind } from '@/shared/domain/app-error';

const KEYS: Record<AppErrorKind, string> = {
  validation: 'errors.validation',
  not_found: 'errors.notFound',
  conflict: 'errors.conflict',
  session_expired: 'errors.sessionExpired',
  invalid_credentials: 'errors.invalidCredentials',
  unavailable: 'errors.unavailable',
  rate_limited: 'errors.tooManyAttempts',
  forbidden: 'errors.forbidden',
  network: 'errors.network',
  unexpected: 'errors.unexpected',
};

/** A message key under `errors.*` for an error; views translate it. */
export function errorMessageKey(
  error: unknown,
  overrides: Partial<Record<AppErrorKind, string>> = {},
): string {
  if (!isAppError(error)) return KEYS.unexpected;
  return overrides[error.kind] ?? KEYS[error.kind];
}

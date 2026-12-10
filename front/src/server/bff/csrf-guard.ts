import 'server-only';
import { errorResponse } from './bff-envelope';

const SAFE_METHODS = new Set(['GET', 'HEAD']);

/**
 * ADR 0032: on unsafe methods the request must come from the app's own origin and carry
 * `X-CSRF-Protection: 1`. Returns the 403 response, or null when the request may proceed.
 */
export function checkCsrf(
  request: Request,
  options: { appOrigin?: string | undefined },
): Response | null {
  if (SAFE_METHODS.has(request.method.toUpperCase())) return null;
  const expectedOrigin = options.appOrigin ?? new URL(request.url).origin;
  const origin = request.headers.get('origin');
  const sameOrigin =
    origin !== null
      ? origin === expectedOrigin
      : request.headers.get('sec-fetch-site') === 'same-origin';
  const hasHeader = request.headers.get('x-csrf-protection') === '1';
  if (!sameOrigin || !hasHeader) return errorResponse(403, 'forbidden');
  return null;
}

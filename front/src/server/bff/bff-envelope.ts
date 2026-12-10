import 'server-only';

const STATUS_TEXT: Record<number, string> = {
  400: 'Bad Request',
  401: 'Unauthorized',
  403: 'Forbidden',
  404: 'Not Found',
  413: 'Payload Too Large',
  429: 'Too Many Requests',
  502: 'Bad Gateway',
};

export function timestamp(now: Date = new Date()): string {
  return now.toISOString().replace(/\.\d+Z$/, 'Z');
}

/** The error envelope core uses, for answers the BFF produces itself. */
export function errorResponse(
  status: number,
  code: string,
  init: { headers?: HeadersInit; now?: Date } = {},
): Response {
  const headers = new Headers(init.headers);
  headers.set('content-type', 'application/json');
  headers.set('cache-control', 'no-store');
  return new Response(
    JSON.stringify({
      status: 'error',
      message: STATUS_TEXT[status] ?? 'Error',
      data: { code },
      timestamp: timestamp(init.now),
    }),
    { status, headers },
  );
}

export function successResponse(
  status: number,
  data: unknown,
  init: { headers?: HeadersInit; now?: Date } = {},
): Response {
  const headers = new Headers(init.headers);
  headers.set('content-type', 'application/json');
  headers.set('cache-control', 'no-store');
  return new Response(
    JSON.stringify({
      status: 'success',
      message: status === 201 ? 'Created' : 'OK',
      data,
      timestamp: timestamp(init.now),
    }),
    { status, headers },
  );
}

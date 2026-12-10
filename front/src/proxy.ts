import { NextResponse, type NextRequest } from 'next/server';
import { buildCsp } from '@/server/bff/content-security-policy';

const AUTH_PAGES = new Set(['/login', '/register']);

function newNonce(): string {
  return btoa(crypto.randomUUID());
}

/** Route guard (presence of the refresh cookie only; core decides validity) and CSP nonce. */
export function proxy(request: NextRequest): NextResponse {
  const nonce = newNonce();
  const csp = buildCsp(nonce, process.env.NODE_ENV === 'development');
  const { pathname, search } = request.nextUrl;
  const hasSession = request.cookies.has('et_refresh');

  let response: NextResponse;
  if (!hasSession && !AUTH_PAGES.has(pathname)) {
    const url = request.nextUrl.clone();
    url.pathname = '/login';
    url.search = `?next=${encodeURIComponent(pathname + search)}`;
    response = NextResponse.redirect(url, 307);
  } else if (hasSession && AUTH_PAGES.has(pathname)) {
    const url = request.nextUrl.clone();
    url.pathname = '/';
    url.search = '';
    response = NextResponse.redirect(url, 307);
  } else {
    const headers = new Headers(request.headers);
    headers.set('x-nonce', nonce);
    headers.set('content-security-policy', csp);
    response = NextResponse.next({ request: { headers } });
  }
  response.headers.set('content-security-policy', csp);
  return response;
}

export const config = {
  matcher: ['/((?!_next/|bff/|favicon\\.ico|.*\\.[a-zA-Z0-9]+$).*)'],
};

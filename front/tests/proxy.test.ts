// @vitest-environment node
import { NextRequest } from 'next/server';
import { describe, expect, it } from 'vitest';
import { config, proxy } from '@/proxy';

const get = (path: string, cookie?: string) =>
  new NextRequest(`http://localhost:3000${path}`, cookie ? { headers: { cookie } } : {});

describe('proxy.ts (route guard and CSP)', () => {
  it('redirects a page without a session to /login with next', () => {
    const response = proxy(get('/expenses?tab=a'));
    expect(response.status).toBe(307);
    const location = new URL(response.headers.get('location')!);
    expect(location.pathname).toBe('/login');
    expect(location.searchParams.get('next')).toBe('/expenses?tab=a');
  });
  it('redirects / with next=/', () => {
    const location = new URL(proxy(get('/')).headers.get('location')!);
    expect(location.search).toBe('?next=%2F');
  });
  it('lets /login and /register through without a session', () => {
    expect(proxy(get('/login')).status).toBe(200);
    expect(proxy(get('/register')).status).toBe(200);
  });
  it('bounces /login and /register with a session to /', () => {
    for (const path of ['/login', '/register']) {
      const response = proxy(get(path, 'et_refresh=abc'));
      expect(response.status).toBe(307);
      expect(new URL(response.headers.get('location')!).pathname).toBe('/');
    }
  });
  it('lets an authenticated page through', () => {
    expect(proxy(get('/', 'et_refresh=abc')).status).toBe(200);
  });
  it('sets the CSP with a different nonce per request and passes it to the app', () => {
    const a = proxy(get('/login'));
    const b = proxy(get('/login'));
    const cspA = a.headers.get('content-security-policy')!;
    const cspB = b.headers.get('content-security-policy')!;
    const nonce = (csp: string) => /'nonce-([^']+)'/.exec(csp)![1];
    expect(nonce(cspA)).toBeTruthy();
    expect(nonce(cspA)).not.toBe(nonce(cspB));
    expect(a.headers.get('x-middleware-request-x-nonce')).toBe(nonce(cspA));
  });
  it('also sets the CSP on redirects', () => {
    expect(proxy(get('/')).headers.get('content-security-policy')).toContain('nonce-');
  });
  it('matches pages but not /bff, /_next or static files', () => {
    const pattern = new RegExp(`^${config.matcher[0]}$`);
    expect(pattern.test('/')).toBe(true);
    expect(pattern.test('/login')).toBe(true);
    expect(pattern.test('/expenses/1')).toBe(true);
    expect(pattern.test('/bff/core/me')).toBe(false);
    expect(pattern.test('/_next/static/a.js')).toBe(false);
    expect(pattern.test('/favicon.ico')).toBe(false);
    expect(pattern.test('/logo.png')).toBe(false);
  });
});

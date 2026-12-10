// @vitest-environment node
import { describe, expect, it } from 'vitest';
import { checkCsrf } from '@/server/bff/csrf-guard';

const URL_ = 'http://localhost:3000/bff/auth/login';
const req = (method: string, headers: Record<string, string>) =>
  new Request(URL_, { method, headers });

describe('checkCsrf', () => {
  it('passes a same-origin request with the custom header', () => {
    expect(
      checkCsrf(req('POST', { origin: 'http://localhost:3000', 'x-csrf-protection': '1' }), {}),
    ).toBeNull();
  });
  it('passes GET and HEAD without anything', () => {
    expect(checkCsrf(req('GET', {}), {})).toBeNull();
    expect(checkCsrf(req('HEAD', {}), {})).toBeNull();
  });
  it('uses Sec-Fetch-Site when Origin is absent', () => {
    expect(
      checkCsrf(req('POST', { 'sec-fetch-site': 'same-origin', 'x-csrf-protection': '1' }), {}),
    ).toBeNull();
    expect(
      checkCsrf(req('POST', { 'sec-fetch-site': 'cross-site', 'x-csrf-protection': '1' }), {}),
    ).not.toBeNull();
    expect(checkCsrf(req('POST', { 'x-csrf-protection': '1' }), {})).not.toBeNull();
  });
  it.each(['https://evil.example', 'null', 'http://localhost:3001'])(
    'rejects origin %s with 403 forbidden',
    async (origin) => {
      const denied = checkCsrf(req('POST', { origin, 'x-csrf-protection': '1' }), {});
      expect(denied?.status).toBe(403);
      const body = await denied?.json();
      expect(body.status).toBe('error');
      expect(body.data.code).toBe('forbidden');
    },
  );
  it('rejects a missing or wrong custom header', () => {
    const origin = 'http://localhost:3000';
    expect(checkCsrf(req('POST', { origin }), {})?.status).toBe(403);
    expect(checkCsrf(req('POST', { origin, 'x-csrf-protection': '0' }), {})?.status).toBe(403);
  });
  it.each(['PUT', 'PATCH', 'DELETE'])('guards %s', (method) => {
    expect(checkCsrf(req(method, { origin: 'https://evil.example' }), {})?.status).toBe(403);
  });
  it('honours the APP_ORIGIN override', () => {
    const appOrigin = 'https://app.example.com';
    expect(
      checkCsrf(req('POST', { origin: appOrigin, 'x-csrf-protection': '1' }), { appOrigin }),
    ).toBeNull();
    expect(
      checkCsrf(req('POST', { origin: 'http://localhost:3000', 'x-csrf-protection': '1' }), {
        appOrigin,
      })?.status,
    ).toBe(403);
  });
});

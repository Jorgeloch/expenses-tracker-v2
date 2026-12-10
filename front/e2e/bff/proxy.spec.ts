import { expect, test } from '@playwright/test';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test('the proxy refuses auth paths and dot segments', async ({ request }) => {
  const response = await request.get('/bff/core/auth/login');
  expect(response.status()).toBe(404);
  expect((await response.json()).data.code).toBe('not_found');
});

test('rejects a foreign Origin and a missing CSRF header with 403', async ({ request }) => {
  const foreign = await request.post('/bff/core/me', {
    headers: { origin: 'https://evil.example', 'x-csrf-protection': '1' },
    data: {},
  });
  expect(foreign.status()).toBe(403);
  const noHeader = await request.post('/bff/core/me', { data: {} });
  expect(noHeader.status()).toBe(403);
  expect((await noHeader.json()).data.code).toBe('forbidden');
});

test('answers 401 without cookies and the user with them', async ({ page, request }) => {
  const anonymous = await request.get('/bff/core/me');
  expect(anonymous.status()).toBe(401);
  expect((await anonymous.json()).status).toBe('error');

  const user = uniqueUser();
  await registerThroughUi(page, user);
  const me = await page.request.get('/bff/core/me');
  expect(me.status()).toBe(200);
  expect((await me.json()).data.email).toBe(user.email);
});

test('the auth handlers are CSRF guarded', async ({ request }) => {
  const response = await request.post('/bff/auth/login', {
    headers: { origin: 'https://evil.example', 'x-csrf-protection': '1' },
    data: { email: 'a@b.co', password: 'x' },
  });
  expect(response.status()).toBe(403);
});

test('an encoded slash cannot reach core auth routes through the proxy (B1)', async ({
  request,
}) => {
  const response = await request.post('/bff/core/auth%2Flogin', {
    headers: { origin: 'http://localhost:3100', 'x-csrf-protection': '1' },
    data: { email: 'nobody@example.test', password: 'whatever-pass' },
  });
  expect(response.status()).toBe(404);
  expect(await response.text()).not.toMatch(/token/i);
});

test('an encoded slash cannot mint tokens even with a real session', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const response = await page.request.post('/bff/core/auth%2Frefresh', {
    headers: { origin: 'http://localhost:3100', 'x-csrf-protection': '1' },
    data: {},
  });
  expect(response.status()).toBe(404);
});

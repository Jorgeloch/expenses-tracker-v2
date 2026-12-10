import { expect, test } from '@playwright/test';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test('pages carry a nonce CSP and the security headers', async ({ page }) => {
  const response = await page.goto('/login');
  const headers = response!.headers();
  const csp = headers['content-security-policy']!;
  expect(csp).toMatch(/script-src[^;]*'nonce-[^']+'/);
  expect(csp.split(';').find((d) => d.trim().startsWith('script-src'))).not.toContain(
    "'unsafe-inline'",
  );
  expect(csp).toContain("frame-ancestors 'none'");
  expect(headers['x-content-type-options']).toBe('nosniff');
  expect(headers['referrer-policy']).toBe('strict-origin-when-cross-origin');
});

test('the nonce changes per request', async ({ request }) => {
  const nonce = async () =>
    /'nonce-([^']+)'/.exec((await request.get('/login')).headers()['content-security-policy']!)![1];
  expect(await nonce()).not.toBe(await nonce());
});

test('no CSP violations on login, register and home', async ({ page }) => {
  const violations: string[] = [];
  page.on('console', (message) => {
    if (/content security policy/i.test(message.text())) violations.push(message.text());
  });
  await page.goto('/login');
  await page.goto('/register');
  await registerThroughUi(page, uniqueUser());
  await page.waitForLoadState('networkidle');
  expect(violations).toEqual([]);
});

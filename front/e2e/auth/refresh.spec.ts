import { expect, test } from '@playwright/test';
import { registerThroughUi, sessionCookies, uniqueUser } from '../fixtures/users';

// Core runs with JWT_TTL=20s, so the access token is always inside the BFF's 30 s refresh window.
test('the session is renewed transparently and the refresh token rotates', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const before = (await sessionCookies(page)).refresh?.value;
  await page.reload();
  await expect(page.getByRole('heading', { level: 1, name: 'Olá, Maria!' })).toBeVisible();
  const after = (await sessionCookies(page)).refresh?.value;
  expect(after).toBeTruthy();
  expect(after).not.toBe(before);
});

test('keeps working after the access token has expired', async ({ page }) => {
  test.slow();
  await registerThroughUi(page, uniqueUser());
  await page.waitForTimeout(22_000);
  await page.reload();
  await expect(page.getByRole('heading', { level: 1, name: 'Olá, Maria!' })).toBeVisible();
});

test('two tabs reloading together keep the session (single flight)', async ({ context, page }) => {
  await registerThroughUi(page, uniqueUser());
  const other = await context.newPage();
  await other.goto('/');
  await Promise.all([page.reload(), other.reload()]);
  await expect(page.getByRole('heading', { level: 1, name: 'Olá, Maria!' })).toBeVisible();
  await expect(other.getByRole('heading', { level: 1, name: 'Olá, Maria!' })).toBeVisible();
  await expect(page).toHaveURL(/localhost:\d+\/$/);
});

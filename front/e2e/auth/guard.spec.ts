import { expect, test } from '@playwright/test';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test('/ without a session goes to /login with next', async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveURL(/\/login\?next=%2F$/);
  await expect(page.getByRole('heading', { level: 1, name: 'Entrar' })).toBeVisible();
});

test('/login and /register with a session go to /', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  await page.goto('/login');
  await expect(page).toHaveURL(/localhost:\d+\/$/);
  await page.goto('/register');
  await expect(page).toHaveURL(/localhost:\d+\/$/);
});

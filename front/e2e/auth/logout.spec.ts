import { expect, test } from '@playwright/test';
import { CORE_URL, registerThroughUi, sessionCookies, uniqueUser } from '../fixtures/users';

test('logs out for real', async ({ page, request }) => {
  await registerThroughUi(page, uniqueUser());
  const refreshToken = (await sessionCookies(page)).refresh!.value;

  await page.getByRole('button', { name: 'Menu da conta' }).click();
  await page.getByRole('button', { name: 'Sair' }).click();
  await expect(page).toHaveURL(/\/login/);

  const { access, refresh } = await sessionCookies(page);
  expect(access).toBeUndefined();
  expect(refresh).toBeUndefined();

  await page.goto('/');
  await expect(page).toHaveURL(/\/login\?next=%2F$/);

  const response = await request.post(`${CORE_URL}/auth/refresh`, { data: { refreshToken } });
  expect(response.status()).toBe(401);
});

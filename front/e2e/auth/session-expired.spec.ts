import { expect, test } from '@playwright/test';
import {
  CORE_URL,
  loginOnCore,
  loginThroughUi,
  registerOnCore,
  sessionCookies,
  uniqueUser,
} from '../fixtures/users';

test('garbage cookies end at the expired banner with the cookies deleted', async ({
  page,
  context,
}) => {
  await context.addCookies([
    { name: 'et_refresh', value: 'garbage', url: 'http://localhost:3100' },
    { name: 'et_access', value: 'garbage', url: 'http://localhost:3100' },
  ]);
  await page.goto('/');
  await expect(page).toHaveURL(/\/login\?reason=expired/);
  await expect(page.getByRole('status').filter({ hasText: 'Sua sessão expirou' })).toBeVisible();
  const { access, refresh } = await sessionCookies(page);
  expect(access).toBeUndefined();
  expect(refresh).toBeUndefined();
});

test('a deleted account ends at the expired banner and its refresh token stops working', async ({
  page,
  request,
}) => {
  const user = uniqueUser();
  await registerOnCore(request, user);
  await loginThroughUi(page, user);
  await expect(page.getByRole('heading', { level: 1, name: 'Olá, Maria!' })).toBeVisible();
  const refreshToken = (await sessionCookies(page)).refresh!.value;

  const session = await loginOnCore(request, user);
  const deleted = await request.delete(`${CORE_URL}/me`, {
    headers: { authorization: `Bearer ${session.token}` },
  });
  expect(deleted.status()).toBe(204);

  await page.reload();
  await expect(page).toHaveURL(/\/login\?reason=expired/);
  await expect(page.getByRole('status').filter({ hasText: 'Sua sessão expirou' })).toBeVisible();
  const refused = await request.post(`${CORE_URL}/auth/refresh`, { data: { refreshToken } });
  expect(refused.status()).toBe(401);
});

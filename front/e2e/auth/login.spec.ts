import { expect, test } from '@playwright/test';
import { SCHEMES, expectNoA11yViolations, useScheme } from '../fixtures/axe';
import { loginThroughUi, registerOnCore, uniqueUser } from '../fixtures/users';

test('logs in and lands on the home', async ({ page, request }) => {
  const user = uniqueUser();
  await registerOnCore(request, user);
  await loginThroughUi(page, user);
  await expect(page.getByRole('heading', { level: 1, name: 'Olá, Maria!' })).toBeVisible();
});

test('announces a wrong password in an alert', async ({ page, request }) => {
  const user = uniqueUser();
  await registerOnCore(request, user);
  await loginThroughUi(page, { ...user, password: 'definitely-wrong' });
  const alert = page.locator('form [role="alert"]');
  await expect(alert).toContainText('E-mail ou senha incorretos.');
  await expect(alert).toBeFocused();
});

test('honours a same-origin next and ignores an external one', async ({ page, request }) => {
  const user = uniqueUser();
  await registerOnCore(request, user);
  await loginThroughUi(page, user, '/login?next=%2F');
  await expect(page).toHaveURL(/\/$/);
  await page.context().clearCookies();
  await loginThroughUi(page, user, '/login?next=%2F%2Fevil.example');
  await expect(page).toHaveURL(/localhost:\d+\/$/);
});

test('logs in with the keyboard only, with a visible focus ring', async ({
  page,
  request,
  isMobile,
}) => {
  test.skip(isMobile, 'keyboard path is exercised on desktop');
  const user = uniqueUser();
  await registerOnCore(request, user);
  await page.goto('/login');
  await page.keyboard.press('Tab');
  const email = page.getByRole('textbox', { name: 'E-mail' });
  await expect(email).toBeFocused();
  const outline = await email.evaluate((el) => {
    const group = el.closest('[data-slot]') ?? el;
    const style = getComputedStyle(el);
    const groupStyle = getComputedStyle(group);
    return `${style.outlineStyle}|${style.boxShadow}|${groupStyle.boxShadow}`;
  });
  expect(outline).not.toBe('none|none|none');
  await page.keyboard.type(user.email);
  await page.keyboard.press('Tab');
  await page.keyboard.type(user.password);
  await page.keyboard.press('Enter');
  await expect(page.getByRole('heading', { level: 1, name: 'Olá, Maria!' })).toBeVisible();
});

test('shows the expired banner', async ({ page }) => {
  await page.goto('/login?reason=expired');
  await expect(page.getByRole('status').filter({ hasText: 'Sua sessão expirou' })).toBeVisible();
});

for (const scheme of SCHEMES) {
  test(`has no accessibility violations, empty, errored and expired (${scheme})`, async ({
    page,
  }) => {
    await useScheme(page, scheme);
    await page.goto('/login');
    await expectNoA11yViolations(page);
    await page.getByRole('button', { name: 'Entrar' }).click();
    await expect(page.locator('form [role="alert"]')).toBeVisible();
    await expectNoA11yViolations(page);
    await page.goto('/login?reason=expired');
    await expectNoA11yViolations(page);
  });
}

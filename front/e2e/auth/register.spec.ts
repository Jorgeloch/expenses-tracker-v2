import { expect, test } from '@playwright/test';
import { SCHEMES, expectNoA11yViolations, useScheme } from '../fixtures/axe';
import { registerOnCore, registerThroughUi, sessionCookies, uniqueUser } from '../fixtures/users';

test('registers and lands on the home greeting the user by first name', async ({ page }) => {
  const seen: string[] = [];
  page.on('response', async (response) => {
    if (response.url().includes('/bff/')) seen.push(await response.text().catch(() => ''));
  });
  const user = uniqueUser('Maria Silva');
  await registerThroughUi(page, user);
  await expect(page.getByRole('heading', { level: 1, name: 'Olá, Maria!' })).toBeVisible();

  const { access, refresh } = await sessionCookies(page);
  expect(access?.httpOnly).toBe(true);
  expect(refresh?.httpOnly).toBe(true);
  expect(await page.evaluate(() => document.cookie)).not.toMatch(/et_access|et_refresh/);
  for (const body of seen) expect(body).not.toMatch(/token/i);
  expect(
    await page.evaluate(() => JSON.stringify({ ...localStorage, ...sessionStorage })),
  ).not.toMatch(/token/i);
});

test('shows the taken message on the email field', async ({ page, request }) => {
  const user = uniqueUser();
  await registerOnCore(request, user);
  await page.goto('/register');
  await page.getByRole('textbox', { name: 'Nome' }).fill(user.name);
  await page.getByRole('textbox', { name: 'E-mail' }).fill(user.email);
  await page.getByLabel('Senha', { exact: true }).fill(user.password);
  await page.getByRole('button', { name: 'Criar conta' }).click();
  const email = page.getByRole('textbox', { name: 'E-mail' });
  await expect(email).toHaveAccessibleDescription(/Este e-mail já está em uso\./);
  await expect(email).toHaveAttribute('aria-invalid', 'true');
});

test('validates on the client', async ({ page }) => {
  await page.goto('/register');
  await page.getByRole('button', { name: 'Criar conta' }).click();
  const summary = page.locator('form [role="alert"]');
  await expect(summary).toContainText('Corrija os campos abaixo');
  await expect(summary).toBeFocused();
  await page.getByRole('textbox', { name: 'E-mail' }).fill('nope');
  await page.getByLabel('Senha', { exact: true }).fill('short');
  await page.getByRole('button', { name: 'Criar conta' }).click();
  await expect(page.locator('form [role="alert"]')).toContainText('Informe um e-mail válido.');
  await expect(page.locator('form [role="alert"]')).toContainText(
    'A senha deve ter pelo menos 8 caracteres.',
  );
});

for (const scheme of SCHEMES) {
  test(`has no accessibility violations, empty and with errors (${scheme})`, async ({ page }) => {
    await useScheme(page, scheme);
    await page.goto('/register');
    await expectNoA11yViolations(page);
    await page.getByRole('button', { name: 'Criar conta' }).click();
    await expect(page.locator('form [role="alert"]')).toBeVisible();
    await expectNoA11yViolations(page);
  });
}

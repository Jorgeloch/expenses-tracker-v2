import { expect, test } from '@playwright/test';
import { chooseBank, liveRegion } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test('the full life of an account: create, edit, list, delete', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());

  // "Contas" is in the navigation, current once open.
  await page.getByRole('link', { name: 'Contas' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Contas e cartões' })).toBeFocused();
  await expect(page.getByRole('link', { name: 'Contas' })).toHaveAttribute('aria-current', 'page');

  // Empty state, with the call to action.
  await expect(page.getByText(/Você ainda não tem contas/)).toBeVisible();
  await page.getByRole('link', { name: 'Nova conta' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Nova conta' })).toBeFocused();

  await chooseBank(page, 'Nubank');
  await page.getByRole('textbox', { name: 'Apelido (opcional)' }).fill('Pessoal');
  await page.getByRole('textbox', { name: 'Dia de fechamento' }).fill('25');
  await page.getByRole('textbox', { name: 'Dia de vencimento' }).fill('5');
  await expect(page.locator('[data-example]')).toContainText('entra na fatura que fecha em');
  await page.getByRole('button', { name: 'Salvar' }).click();

  // Detail page: the h1 takes focus and the change is announced.
  await expect(page.getByRole('heading', { level: 1, name: 'Pessoal' })).toBeFocused();
  await expect(liveRegion(page)).toHaveText('Conta criada.');
  await expect(page).toHaveURL(/\/accounts\/[0-9a-f-]{36}$/);
  await expect(page.locator('dl')).toContainText('Nubank');
  await expect(page.locator('dl')).toContainText('Dia 25');
  await expect(page.locator('dl')).toContainText('Dia 5');

  // Edit the days: the live example changes with them.
  await page.getByRole('link', { name: 'Editar conta' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Editar conta' })).toBeFocused();
  await expect(page.getByRole('textbox', { name: 'Dia de fechamento' })).toHaveValue('25');
  await expect(page.getByText(/Mudar os dias vale para novas compras/)).toBeVisible();
  const example = page.locator('p[data-example]');
  const before = await example.textContent();
  await page.getByRole('textbox', { name: 'Dia de vencimento' }).fill('28');
  await expect(example).not.toHaveText(before ?? '');
  await page.getByRole('button', { name: 'Salvar' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Pessoal' })).toBeFocused();
  await expect(liveRegion(page)).toHaveText('Conta atualizada.');
  await expect(page.locator('dl')).toContainText('Dia 28');

  // The list shows the new days.
  await page.getByRole('link', { name: 'Contas', exact: true }).click();
  const row = page.getByRole('link', { name: /Pessoal/ });
  await expect(row).toContainText('Nubank · Fecha dia 25 · Vence dia 28');

  // Delete asks first, and the list is empty again afterwards.
  await row.click();
  await page.getByRole('button', { name: 'Excluir conta' }).click();
  const dialog = page.getByRole('alertdialog', { name: 'Excluir conta' });
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole('button', { name: 'Cancelar' })).toBeFocused();
  await dialog.getByRole('button', { name: 'Excluir conta' }).click();
  await expect(page).toHaveURL(/\/accounts$/);
  await expect(liveRegion(page)).toHaveText('Conta excluída.');
  await expect(page.getByText(/Você ainda não tem contas/)).toBeVisible();
});

test('the form lists every invalid field and links to it', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  await page.goto('/accounts/new');
  await page.getByRole('button', { name: 'Salvar' }).click();
  const summary = page.locator('main').getByRole('alert');
  await expect(summary).toBeFocused();
  await expect(summary.getByRole('link', { name: 'Preencha este campo.' })).toHaveCount(3);
  await summary.getByRole('link', { name: 'Preencha este campo.' }).first().click();
  await expect(page.getByRole('button', { name: /Banco/ })).toBeFocused();
  await page.getByRole('textbox', { name: 'Dia de fechamento' }).fill('32');
  await page.getByRole('textbox', { name: 'Dia de fechamento' }).blur();
  await expect(
    page.getByRole('textbox', { name: 'Dia de fechamento' }),
  ).toHaveAccessibleDescription(/Informe um dia entre 1 e 31\./);
});

test('the navigation has Contas on phones and on desktop', async ({ page }, testInfo) => {
  await registerThroughUi(page, uniqueUser());
  await page.goto('/accounts');
  const nav = page.getByRole('navigation', { name: 'Principal' });
  await expect(nav).toHaveCount(1);
  await expect(nav.getByRole('link', { name: 'Contas' })).toHaveAttribute('aria-current', 'page');
  await expect(nav.getByRole('link', { name: 'Início' })).not.toHaveAttribute('aria-current');
  void testInfo;
});

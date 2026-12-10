import { expect, test } from '@playwright/test';
import { createAccount } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test.beforeEach(({}, testInfo) => test.skip(testInfo.project.name !== 'desktop'));

test('keyboard only: create an account, use the card dialog and the confirmation', async ({
  page,
}) => {
  await registerThroughUi(page, uniqueUser());
  await page.goto('/accounts/new');

  // Bank: open with Enter, pick with the arrows.
  await page.getByRole('button', { name: /Banco/ }).focus();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('listbox')).toBeVisible();
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Enter');
  await expect(page.getByRole('button', { name: /Banco/ })).toContainText(/Inter|Nubank/);

  await page.keyboard.press('Tab');
  await expect(page.getByRole('textbox', { name: 'Apelido (opcional)' })).toBeFocused();
  await page.keyboard.type('Teclado');
  await page.keyboard.press('Tab');
  await page.keyboard.type('8');
  await page.keyboard.press('Tab');
  await page.keyboard.type('15');
  await page.keyboard.press('Tab');
  await expect(page.getByRole('button', { name: 'Salvar' })).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('heading', { level: 1, name: 'Teclado' })).toBeFocused();

  // Card dialog: focus is trapped; Esc restores it to the opener.
  const add = page.getByRole('button', { name: 'Adicionar cartão' });
  await add.focus();
  await page.keyboard.press('Enter');
  const dialog = page.getByRole('dialog', { name: 'Adicionar cartão' });
  await expect(dialog).toBeVisible();
  for (let step = 0; step < 8; step += 1) {
    await page.keyboard.press('Tab');
    expect(await dialog.evaluate((el) => el.contains(document.activeElement))).toBe(true);
  }
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);
  await expect(add).toBeFocused();

  // The confirmation opens with focus on Cancelar; Esc closes it.
  await page.getByRole('button', { name: 'Excluir conta' }).focus();
  await page.keyboard.press('Enter');
  await expect(
    page.getByRole('alertdialog').getByRole('button', { name: 'Cancelar' }),
  ).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(page.getByRole('alertdialog')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Excluir conta' })).toBeFocused();
});

test('the rows of the list are reachable and open with the keyboard', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page, { nickname: 'Navegável' });
  await page.goto('/accounts');
  await page.getByRole('link', { name: /Navegável/ }).focus();
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL(new RegExp(`/accounts/${account.id}$`));
});

import { expect, test } from '@playwright/test';
import { createAccount, liveRegion } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test('the list is paged with the page in the URL', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  for (let index = 1; index <= 21; index += 1) {
    await createAccount(page, { nickname: `Conta ${String(index).padStart(2, '0')}` });
  }

  await page.goto('/accounts');
  const nav = page.getByRole('navigation', { name: 'Paginação' });
  await expect(nav).toContainText('Página 1 de 2');
  await expect(page.getByRole('link', { name: /Conta 01/ })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Página anterior' })).toBeDisabled();

  await page.getByRole('button', { name: 'Próxima página' }).click();
  await expect(page).toHaveURL(/\/accounts\?page=2$/);
  // The pressed button is now disabled: focus moves to the other one, and the page is announced.
  await expect(page.getByRole('button', { name: 'Página anterior' })).toBeFocused();
  await expect(liveRegion(page)).toHaveText('Página 2 de 2');
  await expect(nav).toContainText('Página 2 de 2');
  await expect(page.getByRole('link', { name: /Conta 21/ })).toBeVisible();
  await expect(page.getByRole('link', { name: /Conta 01/ })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Próxima página' })).toBeDisabled();

  await page.reload();
  await expect(nav).toContainText('Página 2 de 2');

  await page.goBack();
  await expect(page).toHaveURL(/\/accounts$/);
  await expect(nav).toContainText('Página 1 de 2');

  // An out-of-range or malformed page is corrected in the URL.
  await page.goto('/accounts?page=99');
  await expect(nav).toContainText('Página 2 de 2');
  await expect(page).toHaveURL(/\/accounts\?page=2$/);
  await page.goto('/accounts?page=abc');
  await expect(nav).toContainText('Página 1 de 2');
  await expect(page).toHaveURL(/\/accounts$/);
});

test('deleting the last account of the last page goes back one page', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  for (let index = 1; index <= 21; index += 1) {
    await createAccount(page, { nickname: `Conta ${String(index).padStart(2, '0')}` });
  }
  await page.goto('/accounts?page=2');
  await page.getByRole('link', { name: /Conta 21/ }).click();
  await page.getByRole('button', { name: 'Excluir conta' }).click();
  await page.getByRole('alertdialog').getByRole('button', { name: 'Excluir conta' }).click();
  await expect(page).toHaveURL(/\/accounts$/);
  await expect(page.getByRole('link', { name: /Conta 20/ })).toBeVisible();
  await expect(page.getByRole('navigation', { name: 'Paginação' })).toHaveCount(0);
});

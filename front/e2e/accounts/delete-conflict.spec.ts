import { expect, test } from '@playwright/test';
import { createAccount, createExpense, deleteExpense } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test('an account with expenses cannot be deleted: the 409 is shown inside the dialog', async ({
  page,
}) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page, { nickname: 'Com despesa' });
  const expense = await createExpense(page, account.id);

  await page.goto(`/accounts/${account.id}`);
  await page.getByRole('button', { name: 'Excluir conta' }).click();
  const dialog = page.getByRole('alertdialog', { name: 'Excluir conta' });
  await dialog.getByRole('button', { name: 'Excluir conta' }).click();
  await expect(dialog.getByRole('alert')).toContainText(
    'Esta conta tem despesas ou despesas recorrentes.',
  );
  await expect(dialog).toBeVisible();

  await dialog.getByRole('button', { name: 'Cancelar' }).click();
  await expect(dialog).toHaveCount(0);
  await page.goto('/accounts');
  await expect(page.getByRole('link', { name: /Com despesa/ })).toBeVisible();

  // Once the expense is gone the account can be deleted.
  await deleteExpense(page, expense.id);
  await page.getByRole('link', { name: /Com despesa/ }).click();
  await page.getByRole('button', { name: 'Excluir conta' }).click();
  await page.getByRole('alertdialog').getByRole('button', { name: 'Excluir conta' }).click();
  await expect(page).toHaveURL(/\/accounts$/);
  await expect(page.getByText(/Você ainda não tem contas/)).toBeVisible();
});

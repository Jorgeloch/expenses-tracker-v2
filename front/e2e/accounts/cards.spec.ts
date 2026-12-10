import { expect, test } from '@playwright/test';
import { createAccount, createCard, liveRegion } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test('add, duplicate, edit and delete a card', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page, { nickname: 'Pessoal' });
  await page.goto(`/accounts/${account.id}`);
  await expect(page.getByText(/Nenhum cartão cadastrado/)).toBeVisible();

  // Add: the dialog closes, focus returns to its button, the change is announced.
  const add = page.getByRole('button', { name: 'Adicionar cartão' });
  await add.click();
  const dialog = page.getByRole('dialog', { name: 'Adicionar cartão' });
  await expect(dialog.getByRole('textbox', { name: 'Últimos 4 dígitos' })).toBeFocused();
  await dialog.getByRole('textbox', { name: 'Últimos 4 dígitos' }).fill('9420');
  await dialog.getByRole('textbox', { name: 'Apelido (opcional)' }).fill('Virtual');
  await dialog.getByRole('button', { name: 'Salvar' }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByText('Final 9420')).toBeVisible();
  await expect(liveRegion(page)).toHaveText('Cartão adicionado.');
  await expect(add).toBeFocused();

  // The same digits again: core's 409 becomes a field message and the dialog stays open.
  await add.click();
  const again = page.getByRole('dialog', { name: 'Adicionar cartão' });
  await again.getByRole('textbox', { name: 'Últimos 4 dígitos' }).fill('9420');
  await again.getByRole('button', { name: 'Salvar' }).click();
  await expect(again.getByRole('textbox', { name: 'Últimos 4 dígitos' })).toHaveAttribute(
    'aria-invalid',
    'true',
  );
  await expect(again).toContainText('Esta conta já tem um cartão com esses 4 dígitos.');
  await again.getByRole('button', { name: 'Cancelar' }).click();
  await expect(again).toHaveCount(0);
  await expect(add).toBeFocused();

  // Edit the nickname.
  const edit = page.getByRole('button', { name: 'Editar cartão final 9420' });
  await edit.click();
  const editing = page.getByRole('dialog', { name: 'Editar cartão' });
  await expect(editing.getByRole('textbox', { name: 'Apelido (opcional)' })).toHaveValue('Virtual');
  await editing.getByRole('textbox', { name: 'Apelido (opcional)' }).fill('Físico');
  await editing.getByRole('button', { name: 'Salvar' }).click();
  await expect(editing).toHaveCount(0);
  await expect(page.getByText('Físico')).toBeVisible();
  await expect(liveRegion(page)).toHaveText('Cartão atualizado.');
  await expect(edit).toBeFocused();

  // Delete: the confirmation, then focus lands on the "Cartões" heading.
  await page.getByRole('button', { name: 'Excluir cartão final 9420' }).click();
  const confirm = page.getByRole('alertdialog', { name: 'Excluir cartão' });
  await expect(confirm.getByRole('button', { name: 'Cancelar' })).toBeFocused();
  await confirm.getByRole('button', { name: 'Excluir cartão' }).click();
  await expect(confirm).toHaveCount(0);
  await expect(page.getByRole('heading', { level: 2, name: 'Cartões' })).toBeFocused();
  await expect(liveRegion(page)).toHaveText('Cartão excluído.');
  await expect(page.getByText('Final 9420')).toHaveCount(0);

  // The digits can be used again.
  await add.click();
  const reuse = page.getByRole('dialog', { name: 'Adicionar cartão' });
  await reuse.getByRole('textbox', { name: 'Últimos 4 dígitos' }).fill('9420');
  await reuse.getByRole('button', { name: 'Salvar' }).click();
  await expect(page.getByText('Final 9420')).toBeVisible();
});

test('Esc closes the card dialog and nothing is saved', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page);
  await createCard(page, account.id, '1111');
  await page.goto(`/accounts/${account.id}`);
  await page.getByRole('button', { name: 'Adicionar cartão' }).click();
  await page.getByRole('dialog').getByRole('textbox', { name: 'Últimos 4 dígitos' }).fill('2222');
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Adicionar cartão' })).toBeFocused();
  await expect(page.getByText('Final 2222')).toHaveCount(0);
  await expect(page.getByText('Final 1111')).toBeVisible();
});

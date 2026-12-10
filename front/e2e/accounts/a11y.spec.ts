import { expect, test, type Page } from '@playwright/test';
import { SCHEMES, expectNoA11yViolations, useScheme as applyScheme } from '../fixtures/axe';
import { chooseBank, createAccount, createCard, createExpense } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

async function signedIn(page: Page, scheme: 'light' | 'dark') {
  await applyScheme(page, scheme);
  await registerThroughUi(page, uniqueUser());
}

for (const scheme of SCHEMES) {
  test.describe(`axe, ${scheme}`, () => {
    test('list: empty, with items and in error', async ({ page }) => {
      await signedIn(page, scheme);
      await page.goto('/accounts');
      await expect(page.getByText(/Você ainda não tem contas/)).toBeVisible();
      await expectNoA11yViolations(page);

      for (let index = 0; index < 21; index += 1)
        await createAccount(page, { nickname: `Conta ${index}` });
      await page.reload();
      await expect(page.getByRole('navigation', { name: 'Paginação' })).toBeVisible();
      await expectNoA11yViolations(page);
    });

    test('list in error', async ({ page }) => {
      await signedIn(page, scheme);
      await page.route('**/bff/core/bank-accounts*', (route) => route.abort());
      await page.goto('/accounts');
      await expect(page.locator('main').getByRole('alert')).toBeVisible();
      await expectNoA11yViolations(page);
    });

    test('form: empty, filled, with errors; and edit', async ({ page }) => {
      await signedIn(page, scheme);
      await page.goto('/accounts/new');
      await expect(page.getByRole('button', { name: /Banco/ })).toBeVisible();
      await expectNoA11yViolations(page);

      await page.getByRole('button', { name: 'Salvar' }).click();
      await expect(page.locator('main').getByRole('alert')).toBeVisible();
      await expectNoA11yViolations(page);

      await chooseBank(page, 'Nubank');
      await page.getByRole('textbox', { name: 'Dia de fechamento' }).fill('25');
      await page.getByRole('textbox', { name: 'Dia de vencimento' }).fill('5');
      await expect(page.locator('p[data-example]')).toContainText('entra na fatura');
      await expectNoA11yViolations(page);

      await page.getByRole('button', { name: /Banco/ }).click();
      await expect(page.getByRole('listbox')).toBeVisible();
      await expectNoA11yViolations(page);
      await page.keyboard.press('Escape');

      const account = await createAccount(page);
      await page.goto(`/accounts/${account.id}/edit`);
      await expect(page.getByRole('textbox', { name: 'Dia de fechamento' })).toHaveValue('1');
      await expect(page.getByRole('link', { name: 'Voltar para a conta' })).toBeVisible();
      await expectNoA11yViolations(page);
    });

    test('detail with cards, the card dialog and the confirmations', async ({ page }) => {
      await signedIn(page, scheme);
      const account = await createAccount(page, { nickname: 'Pessoal' });
      await createCard(page, account.id, '9420', 'Virtual');
      await createExpense(page, account.id);
      await page.goto(`/accounts/${account.id}`);
      await expect(page.getByText('Final 9420')).toBeVisible();
      await expect(page.getByRole('link', { name: 'Voltar para Contas' })).toBeVisible();
      await expect(page.getByRole('region', { name: 'Dados da conta' })).toBeVisible();
      await expect(page.getByRole('region', { name: 'Cartões' })).toBeVisible();
      await expectNoA11yViolations(page);

      await page.getByRole('button', { name: 'Adicionar cartão' }).click();
      const dialog = page.getByRole('dialog', { name: 'Adicionar cartão' });
      await expect(dialog).toBeVisible();
      await expectNoA11yViolations(page);
      await dialog.getByRole('button', { name: 'Salvar' }).click();
      await expect(dialog.getByRole('alert')).toBeVisible();
      await expectNoA11yViolations(page);
      await page.keyboard.press('Escape');

      await page.getByRole('button', { name: 'Excluir cartão final 9420' }).click();
      await expect(page.getByRole('alertdialog')).toBeVisible();
      await expectNoA11yViolations(page);
      await page.keyboard.press('Escape');

      await page.getByRole('button', { name: 'Excluir conta' }).click();
      const confirm = page.getByRole('alertdialog');
      await confirm.getByRole('button', { name: 'Excluir conta' }).click();
      await expect(confirm.getByRole('alert')).toBeVisible();
      await expectNoA11yViolations(page);
    });

    test('not found', async ({ page }) => {
      await signedIn(page, scheme);
      await page.goto('/accounts/abc');
      await expect(
        page.getByRole('heading', { level: 1, name: 'Conta não encontrada' }),
      ).toBeVisible();
      await expectNoA11yViolations(page);
    });
  });
}

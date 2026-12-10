import { expect, test, type Locator, type Page } from '@playwright/test';
import { createAccount } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

/** The box once it has stopped moving: two equal readings, bounded retries, never null. */
async function stableBox(locator: Locator) {
  let previous = JSON.stringify(await locator.boundingBox());
  for (let attempt = 0; attempt < 30; attempt += 1) {
    await locator.page().waitForTimeout(100);
    const current = JSON.stringify(await locator.boundingBox());
    if (current !== 'null' && current === previous) {
      return JSON.parse(current) as { x: number; y: number; width: number; height: number };
    }
    previous = current;
  }
  throw new Error('the link never settled');
}

/** A real mouse click at the visible centre of the link, like a finger on a phone. */
async function mouseClick(page: Page, name: string) {
  const link = page.getByRole('link', { name, exact: true });
  await expect(link).toBeVisible();
  const box = await stableBox(link);
  await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
}

test('the back link returns to the remembered list page and focuses the list heading', async ({
  page,
}) => {
  await registerThroughUi(page, uniqueUser());
  for (let index = 1; index <= 21; index += 1) {
    await createAccount(page, { nickname: `Conta ${String(index).padStart(2, '0')}` });
  }
  await page.goto('/accounts');
  await page.getByRole('button', { name: 'Próxima página' }).click();
  await expect(page).toHaveURL(/\/accounts\?page=2$/);
  await page.getByRole('link', { name: /Conta 21/ }).click();
  await expect(page).toHaveURL(/\/accounts\/[0-9a-f-]{36}$/);

  await mouseClick(page, 'Voltar para Contas');
  await expect(page).toHaveURL(/\/accounts\?page=2$/);
  await expect(page.getByRole('heading', { level: 1, name: 'Contas' })).toBeFocused();
});

test('edit goes back to the account, new goes back to the list, a reload forgets the page', async ({
  page,
}) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page, { nickname: 'Pessoal' });

  await page.goto(`/accounts/${account.id}/edit`);
  await mouseClick(page, 'Voltar para a conta');
  await expect(page).toHaveURL(new RegExp(`/accounts/${account.id}$`));
  await expect(page.getByRole('heading', { level: 1, name: 'Pessoal' })).toBeFocused();

  await page.goto('/accounts/new');
  await mouseClick(page, 'Voltar para Contas');
  await expect(page).toHaveURL(/\/accounts$/);

  // A fresh load of the detail page has no remembered list page.
  await page.goto(`/accounts/${account.id}`);
  await expect(page.getByRole('link', { name: 'Voltar para Contas' })).toHaveAttribute(
    'href',
    '/accounts',
  );
});

test('the back link is in the header of a not-found account', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  await page.goto('/accounts/00000000-0000-7000-8000-000000000000');
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  await mouseClick(page, 'Voltar para Contas');
  await expect(page).toHaveURL(/\/accounts$/);
});

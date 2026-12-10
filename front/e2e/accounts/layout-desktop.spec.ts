import { expect, test } from '@playwright/test';
import { createAccount, createCard } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test.beforeEach(({}, testInfo) => test.skip(testInfo.project.name !== 'desktop'));

test('the two regions are side by side, account on the left, top-aligned', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page, { nickname: 'Pessoal' });
  await createCard(page, account.id, '9420', 'Virtual');
  await page.goto(`/accounts/${account.id}`);
  await expect(page.getByText('Final 9420')).toBeVisible();
  const info = (await page.getByRole('region', { name: 'Dados da conta' }).boundingBox())!;
  const cards = (await page.getByRole('region', { name: 'Cartões' }).boundingBox())!;
  expect(info.x).toBeLessThan(cards.x);
  expect(Math.abs(info.y - cards.y)).toBeLessThan(2);
  expect(info.width).toBeLessThan(cards.width);
});

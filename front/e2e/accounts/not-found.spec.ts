import { randomUUID } from 'node:crypto';
import { expect, test } from '@playwright/test';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

for (const [label, id] of [
  ['an unknown id', randomUUID()],
  ['a malformed id', 'abc'],
]) {
  for (const suffix of ['', '/edit']) {
    test(`${label}${suffix ? ' on the edit page' : ''} shows "Conta não encontrada"`, async ({
      page,
    }) => {
      await registerThroughUi(page, uniqueUser());
      await page.goto(`/accounts/${id}${suffix}`);
      await expect(
        page.getByRole('heading', { level: 1, name: 'Conta não encontrada' }),
      ).toBeVisible();
      await page.getByRole('link', { name: 'Voltar para as contas' }).click();
      await expect(page).toHaveURL(/\/accounts$/);
    });
  }
}

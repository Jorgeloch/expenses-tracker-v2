import { expect, test } from '@playwright/test';
import { createAccount, createCard, noHorizontalScroll, settledBox } from '../fixtures/accounts';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

test.beforeEach(({}, testInfo) => test.skip(testInfo.project.name !== 'mobile'));

const WIDTHS = [320, 360];

test('list, form and detail fit 320 and 360px with 44px targets', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page, {
    nickname: 'Uma conta com um apelido bem longo mesmo',
  });
  await createCard(page, account.id, '9420', 'Cartão virtual com apelido longo para quebrar linha');
  for (let index = 0; index < 20; index += 1) await createAccount(page);

  for (const width of WIDTHS) {
    await page.setViewportSize({ width, height: 700 });

    await page.goto('/accounts');
    await expect(page.getByRole('navigation', { name: 'Paginação' })).toBeVisible();
    expect(await noHorizontalScroll(page)).toBe(true);
    const row = page.getByRole('link', { name: /Uma conta com um apelido/ });
    expect((await row.boundingBox())!.height).toBeGreaterThanOrEqual(56);
    for (const name of ['Nova conta', 'Página anterior', 'Próxima página']) {
      const target = page.getByRole(name === 'Nova conta' ? 'link' : 'button', { name });
      const box = (await target.boundingBox())!;
      expect(box.width, `${name} width`).toBeGreaterThanOrEqual(44);
      expect(box.height, `${name} height`).toBeGreaterThanOrEqual(44);
    }

    await page.goto('/accounts/new');
    await expect(page.getByRole('textbox', { name: 'Dia de vencimento' })).toBeVisible();
    expect(await noHorizontalScroll(page)).toBe(true);
    for (const target of [
      page.getByRole('button', { name: /Banco/ }),
      page.getByRole('textbox', { name: 'Apelido (opcional)' }),
      page.getByRole('textbox', { name: 'Dia de fechamento' }),
      page.getByRole('textbox', { name: 'Dia de vencimento' }),
      page.getByRole('button', { name: 'Salvar' }),
      page.getByRole('link', { name: 'Cancelar' }),
    ]) {
      expect((await target.boundingBox())!.height).toBeGreaterThanOrEqual(44);
    }

    await page.goto(`/accounts/${account.id}`);
    await expect(page.getByText('Final 9420')).toBeVisible();
    expect(await noHorizontalScroll(page)).toBe(true);
    for (const name of [
      'Editar cartão final 9420',
      'Excluir cartão final 9420',
      'Adicionar cartão',
      'Excluir conta',
    ]) {
      const box = (await page.getByRole('button', { name }).boundingBox())!;
      expect(box.width, `${name} width`).toBeGreaterThanOrEqual(44);
      expect(box.height, `${name} height`).toBeGreaterThanOrEqual(44);
    }
    const edit = (await page
      .getByRole('link', { name: 'Editar conta', exact: true })
      .boundingBox())!;
    expect(edit.height).toBeGreaterThanOrEqual(44);
  }
});

test('the card dialog is full screen on phones and fits 320px', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page);
  for (const width of WIDTHS) {
    await page.setViewportSize({ width, height: 640 });
    await page.goto(`/accounts/${account.id}`);
    await page.getByRole('button', { name: 'Adicionar cartão' }).click();
    const dialog = page.getByRole('dialog', { name: 'Adicionar cartão' });
    await expect(dialog).toBeVisible();
    const box = await settledBox(dialog);
    expect(Math.round(box.width)).toBe(width);
    expect(Math.round(box.height)).toBe(640);
    expect(await noHorizontalScroll(page)).toBe(true);
    for (const name of ['Salvar', 'Cancelar']) {
      expect(
        (await dialog.getByRole('button', { name }).boundingBox())!.height,
      ).toBeGreaterThanOrEqual(44);
    }
    expect(
      (await dialog.getByRole('textbox', { name: 'Últimos 4 dígitos' }).boundingBox())!.height,
    ).toBeGreaterThanOrEqual(44);
    await page.keyboard.press('Escape');
  }
});

test('the delete confirmation fits 320px', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page, { nickname: 'Conta' });
  await page.setViewportSize({ width: 320, height: 640 });
  await page.goto(`/accounts/${account.id}`);
  await page.getByRole('button', { name: 'Excluir conta' }).click();
  const dialog = page.getByRole('alertdialog');
  const box = await settledBox(dialog);
  expect(box.x).toBeGreaterThanOrEqual(0);
  expect(box.x + box.width).toBeLessThanOrEqual(320);
  expect(await noHorizontalScroll(page)).toBe(true);
  for (const name of ['Cancelar', 'Excluir conta']) {
    expect(
      (await dialog.getByRole('button', { name }).boundingBox())!.height,
    ).toBeGreaterThanOrEqual(44);
  }
});

test('the back link is a 44px target not covered by the bars, and the regions stack', async ({
  page,
}) => {
  await registerThroughUi(page, uniqueUser());
  const account = await createAccount(page, { nickname: 'Pessoal' });
  await createCard(page, account.id, '9420', 'Virtual');
  for (const width of WIDTHS) {
    await page.setViewportSize({ width, height: 700 });
    await page.goto(`/accounts/${account.id}`);
    await expect(page.getByText('Final 9420')).toBeVisible();
    const back = page.getByRole('link', { name: 'Voltar para Contas' });
    const box = (await back.boundingBox())!;
    expect(box.width).toBeGreaterThanOrEqual(44);
    expect(box.height).toBeGreaterThanOrEqual(44);
    const covered = await back.evaluate((el) => {
      const r = el.getBoundingClientRect();
      const hit = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
      return hit !== null && el.contains(hit);
    });
    expect(covered).toBe(true);
    const info = (await page.getByRole('region', { name: 'Dados da conta' }).boundingBox())!;
    const cards = (await page.getByRole('region', { name: 'Cartões' }).boundingBox())!;
    expect(info.y).toBeLessThan(cards.y);
    expect(await noHorizontalScroll(page)).toBe(true);

    await page.goto(`/accounts/${account.id}/edit`);
    const editBack = (await page.getByRole('link', { name: 'Voltar para a conta' }).boundingBox())!;
    expect(editBack.height).toBeGreaterThanOrEqual(44);
    expect(await noHorizontalScroll(page)).toBe(true);
  }
});

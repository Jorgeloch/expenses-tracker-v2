import { expect, test } from '@playwright/test';
import { SCHEMES, expectNoA11yViolations, useScheme } from '../fixtures/axe';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

const noHorizontalScroll = (page: import('@playwright/test').Page) =>
  page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);

test.describe('mobile', () => {
  test.beforeEach(({}, testInfo) => test.skip(testInfo.project.name !== 'mobile'));

  test('has a bottom bar, no sidebar and no horizontal scroll at 360 and 320px', async ({
    page,
  }) => {
    await registerThroughUi(page, uniqueUser());
    await expect(page.getByRole('navigation', { name: 'Principal' })).toBeVisible();
    for (const width of [360, 320]) {
      await page.setViewportSize({ width, height: 700 });
      expect(await noHorizontalScroll(page)).toBe(true);
    }
    await expect(page.getByRole('navigation', { name: 'Principal' })).toHaveCount(1);
  });

  test('touch targets are at least 44x44', async ({ page }) => {
    await registerThroughUi(page, uniqueUser());
    const targets = [
      page.getByRole('link', { name: 'Início' }),
      page.getByRole('button', { name: 'Menu da conta' }),
    ];
    for (const target of targets) {
      const box = (await target.boundingBox())!;
      expect(box.width).toBeGreaterThanOrEqual(44);
      expect(box.height).toBeGreaterThanOrEqual(44);
    }
  });

  test('auth forms fit 320px and have 44px controls', async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await page.goto('/login');
    expect(await noHorizontalScroll(page)).toBe(true);
    for (const target of [
      page.getByRole('button', { name: 'Entrar' }),
      page.getByRole('button', { name: 'Mostrar senha' }),
      page.getByRole('textbox', { name: 'E-mail' }),
    ]) {
      expect((await target.boundingBox())!.height).toBeGreaterThanOrEqual(44);
    }
  });
});

test.describe('desktop', () => {
  test.beforeEach(({}, testInfo) => test.skip(testInfo.project.name !== 'desktop'));

  test('shows the sidebar navigation from lg', async ({ page }) => {
    await registerThroughUi(page, uniqueUser());
    const nav = page.getByRole('navigation', { name: 'Principal' });
    await expect(nav).toHaveCount(1);
    await expect(nav.getByRole('link', { name: 'Início' })).toHaveAttribute('aria-current', 'page');
  });
});

test('the skip link is the first Tab stop and moves focus to main', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  await page.goto('/');
  await page.keyboard.press('Tab');
  const skip = page.getByRole('link', { name: 'Ir para o conteúdo' });
  await expect(skip).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(page.locator('#main')).toBeFocused();
});

test('respects reduced motion', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/login');
  const duration = await page
    .getByRole('button', { name: 'Entrar' })
    .evaluate((el) => getComputedStyle(el).transitionDuration);
  expect(parseFloat(duration)).toBeLessThan(0.01);
});

test('the theme choice persists across reloads', async ({ page }) => {
  await registerThroughUi(page, uniqueUser());
  await page.getByRole('button', { name: 'Menu da conta' }).click();
  // HeroUI hides the native radio input; clicking its visible label is what a user does.
  await page.getByRole('radiogroup', { name: 'Tema' }).getByText('Escuro').click();
  await expect(page.getByRole('radio', { name: 'Escuro' })).toBeChecked();
  await expect(page.locator('html')).toHaveClass(/dark/);
  await page.reload();
  await expect(page.locator('html')).toHaveClass(/dark/);
});

for (const scheme of SCHEMES) {
  test(`home and 404 have no accessibility violations (${scheme})`, async ({ page }) => {
    await useScheme(page, scheme);
    await registerThroughUi(page, uniqueUser());
    await expect(page.getByRole('heading', { level: 1 })).toContainText('Olá,');
    await expectNoA11yViolations(page);
    await page.getByRole('button', { name: 'Menu da conta' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expectNoA11yViolations(page);
    await page.keyboard.press('Escape');
    await page.goto('/does-not-exist');
    await expect(
      page.getByRole('heading', { level: 1, name: 'Página não encontrada' }),
    ).toBeVisible();
    await expectNoA11yViolations(page);
  });
}

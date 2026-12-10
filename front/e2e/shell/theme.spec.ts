import { expect, test, type Locator, type Page } from '@playwright/test';
import { expectNoA11yViolations, type Scheme } from '../fixtures/axe';
import { registerThroughUi, uniqueUser } from '../fixtures/users';

type Choice = 'Sistema' | 'Claro' | 'Escuro';

async function choose(page: Page, choice: Choice) {
  const menu = page.getByRole('button', { name: 'Menu da conta' });
  await menu.click();
  await page.getByRole('radiogroup', { name: 'Tema' }).getByText(choice, { exact: true }).click();
  await expect(page.getByRole('radio', { name: choice })).toBeChecked();
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog')).toHaveCount(0);
}

/** A bounding box that stopped moving (the popover animates in), for real-mouse coordinates. */
async function stableBox(locator: Locator) {
  let previous = JSON.stringify(await locator.boundingBox());
  for (let attempt = 0; attempt < 20; attempt += 1) {
    await locator.page().waitForTimeout(100);
    const current = JSON.stringify(await locator.boundingBox());
    if (current === previous)
      return JSON.parse(current) as { x: number; y: number; width: number; height: number };
    previous = current;
  }
  throw new Error('element never settled');
}

/** What the user sees: the page background and the native colour scheme. */
async function appearance(page: Page) {
  return page.evaluate(() => {
    // Computed colours can be lab(): let a canvas convert the page background to sRGB.
    const canvas = document.createElement('canvas');
    canvas.width = canvas.height = 1;
    const context = canvas.getContext('2d')!;
    // A sentinel first: an unparseable colour leaves it in place, which is then reported.
    context.fillStyle = '#ff00ff';
    context.fillStyle = getComputedStyle(document.body).backgroundColor;
    context.fillRect(0, 0, 1, 1);
    const [r = 0, g = 0, b = 0] = context.getImageData(0, 0, 1, 1).data;
    if (r === 255 && g === 0 && b === 255) {
      throw new Error(
        `could not parse the page background colour: ${getComputedStyle(document.body).backgroundColor}`,
      );
    }
    return {
      luminance: (r + g + b) / 3,
      colorScheme: getComputedStyle(document.documentElement).colorScheme,
      htmlClass: document.documentElement.className,
    };
  });
}

const expectLight = async (page: Page) => {
  await expect.poll(async () => (await appearance(page)).luminance).toBeGreaterThan(200);
  expect((await appearance(page)).colorScheme).toContain('light');
};
const expectDark = async (page: Page) => {
  await expect.poll(async () => (await appearance(page)).luminance).toBeLessThan(60);
  expect((await appearance(page)).colorScheme).toContain('dark');
};

for (const os of ['dark', 'light'] as Scheme[]) {
  test.describe(`OS prefers ${os}`, () => {
    test.use({ colorScheme: os, reducedMotion: 'reduce' });

    test('an explicit choice always wins over the OS, and System follows it', async ({ page }) => {
      await registerThroughUi(page, uniqueUser());
      const system = os === 'dark' ? expectDark : expectLight;
      await system(page);

      await choose(page, 'Claro');
      await expectLight(page);
      await expectNoA11yViolations(page);
      await page.reload();
      await expectLight(page);

      await choose(page, 'Escuro');
      await expectDark(page);
      await expectNoA11yViolations(page);
      await page.reload();
      await expectDark(page);

      await choose(page, 'Sistema');
      await system(page);
      await expectNoA11yViolations(page);
    });

    test('the login page honours the stored choice on load', async ({ page }) => {
      await page.addInitScript(() => {
        if (!localStorage.getItem('theme')) localStorage.setItem('theme', 'light');
      });
      await page.goto('/login');
      await expectLight(page);
      await page.evaluate(() => localStorage.setItem('theme', 'dark'));
      await page.reload();
      await expectDark(page);
    });
  });
}

// Root cause of the reported "radio doesn't change": the visible circle was outside the clickable
// label, so only the small text responded. Click each circle with the real mouse, as a user does.
for (const os of ['dark', 'light'] as Scheme[]) {
  test.describe(`radio hit targets, OS prefers ${os}`, () => {
    test.use({ colorScheme: os, reducedMotion: 'reduce' });

    test('clicking the circle, the label or using the keyboard selects an option', async ({
      page,
    }) => {
      await registerThroughUi(page, uniqueUser());
      await page.getByRole('button', { name: 'Menu da conta' }).click();
      const group = page.getByRole('radiogroup', { name: 'Tema' });
      await expect(group.getByRole('radio', { name: 'Sistema' })).toBeChecked();

      const circles = group.locator('[data-slot="radio-control"]');
      const options: Array<[number, Choice]> = [
        [2, 'Escuro'],
        [1, 'Claro'],
        [0, 'Sistema'],
      ];
      for (const [index, choice] of options) {
        const box = await stableBox(circles.nth(index));
        await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
        await expect(group.getByRole('radio', { name: choice })).toBeChecked();
      }

      await group.getByText('Claro', { exact: true }).click();
      await expect(group.getByRole('radio', { name: 'Claro' })).toBeChecked();
      await group.getByRole('radio', { name: 'Claro' }).focus();
      await page.keyboard.press('ArrowRight');
      await expect(group.getByRole('radio', { name: 'Escuro' })).toBeChecked();
      await expectDark(page);
      await page.keyboard.press('ArrowLeft');
      await expect(group.getByRole('radio', { name: 'Claro' })).toBeChecked();
      await expectLight(page);
    });

    test('the touch target of each option is at least 44px high', async ({ page }) => {
      await registerThroughUi(page, uniqueUser());
      await page.getByRole('button', { name: 'Menu da conta' }).click();
      const group = page.getByRole('radiogroup', { name: 'Tema' });
      for (const choice of ['Sistema', 'Claro', 'Escuro']) {
        const option = group.locator('[data-slot="radio"]').filter({ hasText: choice });
        // The clickable label is what the user actually presses, so it must be 44px high too.
        const label = option.locator('[data-slot="radio-content"]');
        // The popover scales in; poll until it has settled at full size.
        for (const target of [option, label]) {
          await expect
            .poll(async () => (await target.boundingBox())?.height ?? 0)
            .toBeGreaterThanOrEqual(44);
        }
      }
    });
  });
}

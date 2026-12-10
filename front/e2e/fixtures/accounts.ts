import { expect, type Locator, type Page } from '@playwright/test';

const APP_ORIGIN = 'http://localhost:3100';

export interface AccountData {
  id: string;
  bankCode: string;
  nickname?: string;
  closingDay: number;
  dueDay: number;
}
export interface CardData {
  id: string;
  lastDigits: string;
  nickname?: string;
}

/** Calls core through the BFF with the page's own session cookies, like the app does. */
async function bff<T>(page: Page, method: 'post' | 'delete', path: string, data?: unknown) {
  const response = await page.request[method](`/bff/core${path}`, {
    headers: { origin: APP_ORIGIN, 'x-csrf-protection': '1' },
    ...(data === undefined ? {} : { data }),
  });
  expect(response.ok(), `${method} ${path} -> ${response.status()}`).toBe(true);
  if (response.status() === 204) return undefined as T;
  return ((await response.json()) as { data: T }).data;
}

export function createAccount(
  page: Page,
  data: Partial<Omit<AccountData, 'id'>> = {},
): Promise<AccountData> {
  return bff<AccountData>(page, 'post', '/bank-accounts', {
    bankCode: 'nubank',
    closingDay: 1,
    dueDay: 9,
    ...data,
  });
}

export function createCard(
  page: Page,
  accountId: string,
  lastDigits: string,
  nickname?: string,
): Promise<CardData> {
  return bff<CardData>(page, 'post', `/bank-accounts/${accountId}/cards`, {
    lastDigits,
    ...(nickname ? { nickname } : {}),
  });
}

/** A credit expense on the account: core then refuses to delete the account (409). */
export function createExpense(page: Page, accountId: string) {
  return bff<{ id: string }>(page, 'post', '/expenses', {
    description: 'Notebook',
    amount: '100.00',
    method: 'CREDIT',
    kind: 'PURCHASE',
    date: '2026-11-20',
    bankAccountId: accountId,
  });
}

export function deleteExpense(page: Page, id: string) {
  return bff<void>(page, 'delete', `/expenses/${id}`);
}

/** The single polite live region of the app shell (not the bill example, which is a `p`). */
export const liveRegion = (page: Page): Locator =>
  page.locator('div[role="status"][aria-live="polite"]');

/** Picks a bank in the HeroUI select, with the real mouse. */
export async function chooseBank(page: Page, name: string) {
  await page.getByRole('button', { name: /Banco/ }).click();
  await page.getByRole('option', { name }).click();
}

export const noHorizontalScroll = (page: Page) =>
  page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth);

/** A box that stopped moving (dialogs animate in). */
export async function settledBox(locator: Locator) {
  let previous = JSON.stringify(await locator.boundingBox());
  for (let attempt = 0; attempt < 20; attempt += 1) {
    await locator.page().waitForTimeout(100);
    const current = JSON.stringify(await locator.boundingBox());
    if (current === previous) {
      return JSON.parse(current) as { x: number; y: number; width: number; height: number };
    }
    previous = current;
  }
  throw new Error('element never settled');
}

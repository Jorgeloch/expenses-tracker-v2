import { randomUUID } from 'node:crypto';
import { expect, type APIRequestContext, type Page } from '@playwright/test';

export const CORE_URL = 'http://localhost:8081/api/v1';

export interface TestUser {
  name: string;
  email: string;
  password: string;
}

export function uniqueUser(name = 'Maria Silva'): TestUser {
  return { name, email: `e2e-${randomUUID()}@example.test`, password: 'e2e-secret-pass' };
}

/** Registers straight on core (used for setup and to check what core says). */
export async function registerOnCore(request: APIRequestContext, user: TestUser) {
  const response = await request.post(`${CORE_URL}/auth/register`, { data: user });
  expect(response.status()).toBe(201);
  return (await response.json()).data as { token: string; refreshToken: string };
}

export async function loginOnCore(request: APIRequestContext, user: TestUser) {
  const response = await request.post(`${CORE_URL}/auth/login`, {
    data: { email: user.email, password: user.password },
  });
  expect(response.status()).toBe(200);
  return (await response.json()).data as { token: string; refreshToken: string };
}

export async function registerThroughUi(page: Page, user: TestUser) {
  await page.goto('/register');
  await page.getByRole('textbox', { name: 'Nome' }).fill(user.name);
  await page.getByRole('textbox', { name: 'E-mail' }).fill(user.email);
  await page.getByLabel('Senha', { exact: true }).fill(user.password);
  await page.getByRole('button', { name: 'Criar conta' }).click();
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Olá,');
}

export async function loginThroughUi(page: Page, user: TestUser, path = '/login') {
  await page.goto(path);
  await page.getByRole('textbox', { name: 'E-mail' }).fill(user.email);
  await page.getByLabel('Senha', { exact: true }).fill(user.password);
  await page.getByRole('button', { name: 'Entrar' }).click();
}

export async function sessionCookies(page: Page) {
  const cookies = await page.context().cookies();
  return {
    access: cookies.find((c) => c.name === 'et_access'),
    refresh: cookies.find((c) => c.name === 'et_refresh'),
  };
}

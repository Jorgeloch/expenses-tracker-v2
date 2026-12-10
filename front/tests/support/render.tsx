import { QueryClientProvider, type QueryClient } from '@tanstack/react-query';
import { render, renderHook, type RenderOptions } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { ThemeProvider } from 'next-themes';
import type { ReactElement, ReactNode } from 'react';
import { vi } from 'vitest';
import messages from '@messages/pt-BR.json';
import { ContainerProvider } from '@/shared/di/container-context';
import type { Container } from '@/shared/di/container';
import { createQueryClient } from '@/shared/presentation/query/query-client';
import { LiveRegion } from '@/shared/presentation/components/live-region';
import { interAccount, inter, nubank, pageOf, pessoal, virtual } from './accounts-fakes';
import { maria } from './fakes';

export function makeContainer(overrides: Partial<Container> = {}): Container {
  return {
    loginUser: { execute: vi.fn(async () => maria) },
    registerUser: { execute: vi.fn(async () => maria) },
    logoutUser: { execute: vi.fn(async () => undefined) },
    getCurrentUser: { execute: vi.fn(async () => maria) },
    listBanks: { execute: vi.fn(async () => [nubank, inter]) },
    listBankAccounts: { execute: vi.fn(async () => pageOf([pessoal, interAccount])) },
    getBankAccount: { execute: vi.fn(async () => pessoal) },
    createBankAccount: { execute: vi.fn(async () => pessoal) },
    updateBankAccount: { execute: vi.fn(async () => pessoal) },
    deleteBankAccount: { execute: vi.fn(async () => undefined) },
    listCards: { execute: vi.fn(async () => pageOf([virtual])) },
    createCard: { execute: vi.fn(async () => virtual) },
    updateCard: { execute: vi.fn(async () => virtual) },
    deleteCard: { execute: vi.fn(async () => undefined) },
    ...overrides,
  };
}

export interface ProviderOptions {
  container?: Container;
  queryClient?: QueryClient;
  onSessionExpired?: () => void;
}

export function makeQueryClient(onSessionExpired: () => void = () => undefined) {
  const client = createQueryClient({ onSessionExpired });
  client.setDefaultOptions({
    queries: { ...client.getDefaultOptions().queries, retry: false },
  });
  return client;
}

export function makeWrapper(options: ProviderOptions = {}) {
  const container = options.container ?? makeContainer();
  const queryClient = options.queryClient ?? makeQueryClient(options.onSessionExpired);
  function Wrapper({ children }: { children: ReactNode }) {
    return (
      <NextIntlClientProvider locale="pt-BR" messages={messages} timeZone="America/Sao_Paulo">
        <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
          <QueryClientProvider client={queryClient}>
            <ContainerProvider container={container}>
              {children}
              <LiveRegion />
            </ContainerProvider>
          </QueryClientProvider>
        </ThemeProvider>
      </NextIntlClientProvider>
    );
  }
  return { Wrapper, container, queryClient };
}

export function renderWithProviders(
  ui: ReactElement,
  options: ProviderOptions & { render?: Omit<RenderOptions, 'wrapper'> } = {},
) {
  const { Wrapper, container, queryClient } = makeWrapper(options);
  return { ...render(ui, { wrapper: Wrapper, ...options.render }), container, queryClient };
}

export function renderHookWithProviders<T>(hook: () => T, options: ProviderOptions = {}) {
  const { Wrapper, container, queryClient } = makeWrapper(options);
  return { ...renderHook(hook, { wrapper: Wrapper }), container, queryClient };
}

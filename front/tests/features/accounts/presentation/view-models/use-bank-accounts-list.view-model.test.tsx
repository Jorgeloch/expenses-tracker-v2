import { waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useBankAccountsListViewModel } from '@/features/accounts/presentation/view-models/use-bank-accounts-list.view-model';
import { NetworkError } from '@/shared/domain/app-error';
import { interAccount, pageOf, pessoal } from '../../../../support/accounts-fakes';
import { navigationState, setSearch } from '../../../../support/navigation';
import { useReturnToStore } from '@/shared/presentation/navigation/return-to.store';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

describe('useBankAccountsListViewModel', () => {
  it('starts loading, then is ready with rows named by nickname or bank', async () => {
    const { result } = renderHookWithProviders(() => useBankAccountsListViewModel());
    expect(result.current.state).toBe('loading');
    await waitFor(() => expect(result.current.state).toBe('ready'));
    expect(result.current.items).toEqual([
      {
        id: 'a1',
        name: 'Pessoal',
        bankName: 'Nubank',
        closingDay: 1,
        dueDay: 9,
        href: '/accounts/a1',
      },
      { id: 'a2', name: 'Inter', bankName: null, closingDay: 8, dueDay: 15, href: '/accounts/a2' },
    ]);
  });

  it('is empty with no accounts', async () => {
    const { result } = renderHookWithProviders(() => useBankAccountsListViewModel(), {
      container: makeContainer({
        listBankAccounts: { execute: vi.fn(async () => pageOf([])) },
      }),
    });
    await waitFor(() => expect(result.current.state).toBe('empty'));
  });

  it('reports an error with its message key and retries', async () => {
    const execute = vi
      .fn()
      .mockRejectedValueOnce(new NetworkError())
      .mockResolvedValue(pageOf([pessoal]));
    const { result } = renderHookWithProviders(() => useBankAccountsListViewModel(), {
      container: makeContainer({ listBankAccounts: { execute } }),
    });
    await waitFor(() => expect(result.current.state).toBe('error'));
    expect(result.current.errorKey).toBe('errors.network');
    result.current.retry();
    await waitFor(() => expect(result.current.state).toBe('ready'));
  });

  it('takes the page from the URL and asks core for it', async () => {
    setSearch('page=2');
    navigationState.pathname = '/accounts';
    const execute = vi.fn(async () => pageOf([interAccount], { page: 2, totalPages: 3 }));
    const { result, queryClient } = renderHookWithProviders(() => useBankAccountsListViewModel(), {
      container: makeContainer({ listBankAccounts: { execute } }),
    });
    await waitFor(() => expect(result.current.state).toBe('ready'));
    expect(execute).toHaveBeenCalledWith({ page: 2 });
    expect(result.current.page).toBe(2);
    expect(result.current.totalPages).toBe(3);
    expect(queryClient.getQueryData(['bank-accounts', { page: 2 }])).toBeDefined();
    result.current.goToPage(3);
    expect(navigationState.router.push).toHaveBeenCalledWith('/accounts?page=3');
  });

  it('falls back to the bank code when the banks fail to load', async () => {
    const { result } = renderHookWithProviders(() => useBankAccountsListViewModel(), {
      container: makeContainer({
        listBanks: { execute: vi.fn().mockRejectedValue(new NetworkError()) },
      }),
    });
    await waitFor(() => expect(result.current.state).toBe('ready'));
    expect(result.current.items[1]?.name).toBe('inter');
  });

  it('remembers its URL (with the page) for the back links', async () => {
    useReturnToStore.setState({ hrefs: {} });
    setSearch('page=2');
    navigationState.pathname = '/accounts';
    const { result } = renderHookWithProviders(() => useBankAccountsListViewModel(), {
      container: makeContainer({
        listBankAccounts: {
          execute: vi.fn(async () => pageOf([interAccount], { page: 2, totalPages: 3 })),
        },
      }),
    });
    await waitFor(() => expect(result.current.state).toBe('ready'));
    expect(useReturnToStore.getState().hrefFor('accounts', '/accounts')).toBe('/accounts?page=2');
  });
});

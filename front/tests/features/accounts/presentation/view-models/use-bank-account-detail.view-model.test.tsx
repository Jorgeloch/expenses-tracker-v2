import { act, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { AccountInUseError } from '@/features/accounts/domain/errors/account-errors';
import { useBankAccountDetailViewModel } from '@/features/accounts/presentation/view-models/use-bank-account-detail.view-model';
import { NetworkError, NotFoundError } from '@/shared/domain/app-error';
import { pessoal } from '../../../../support/accounts-fakes';
import { navigationState } from '../../../../support/navigation';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

describe('useBankAccountDetailViewModel', () => {
  it('loads the account with its display name and bank', async () => {
    const { result, container } = renderHookWithProviders(() =>
      useBankAccountDetailViewModel('a1'),
    );
    expect(result.current.state).toBe('loading');
    await waitFor(() => expect(result.current.state).toBe('ready'));
    expect(container.getBankAccount.execute).toHaveBeenCalledWith('a1');
    expect(result.current.account).toEqual(pessoal);
    expect(result.current.name).toBe('Pessoal');
    expect(result.current.bankName).toBe('Nubank');
    expect(result.current.editHref).toBe('/accounts/a1/edit');
  });

  it('is notFound on a 404 and error on other failures', async () => {
    const missing = renderHookWithProviders(() => useBankAccountDetailViewModel('x'), {
      container: makeContainer({
        getBankAccount: { execute: vi.fn().mockRejectedValue(new NotFoundError()) },
      }),
    });
    await waitFor(() => expect(missing.result.current.state).toBe('notFound'));
    const broken = renderHookWithProviders(() => useBankAccountDetailViewModel('x'), {
      container: makeContainer({
        getBankAccount: { execute: vi.fn().mockRejectedValue(new NetworkError()) },
      }),
    });
    await waitFor(() => expect(broken.result.current.state).toBe('error'));
    expect(broken.result.current.errorKey).toBe('errors.network');
  });

  it('gives the live example for today', async () => {
    vi.useFakeTimers({ toFake: ['Date'], now: new Date('2026-12-10T15:00:00Z') });
    try {
      const { result } = renderHookWithProviders(() => useBankAccountDetailViewModel('a1'));
      await vi.waitFor(() => expect(result.current.state).toBe('ready'));
      expect(result.current.example).toEqual({
        today: '2026-12-10',
        closesOn: '2027-01-01',
        dueOn: '2027-01-09',
      });
    } finally {
      vi.useRealTimers();
    }
  });

  describe('delete', () => {
    const open = async (container = makeContainer()) => {
      const rendered = renderHookWithProviders(() => useBankAccountDetailViewModel('a1'), {
        container,
      });
      await waitFor(() => expect(rendered.result.current.state).toBe('ready'));
      act(() => rendered.result.current.deleteDialog.onOpenChange(true));
      expect(rendered.result.current.deleteDialog.isOpen).toBe(true);
      return rendered;
    };

    it('deletes, drops the detail and cards caches, invalidates the list, announces and goes to the list', async () => {
      const { result, queryClient, container } = await open();
      queryClient.setQueryData(['cards', 'a1', { page: 1 }], { items: [] });
      const invalidate = vi.spyOn(queryClient, 'invalidateQueries');
      await act(() => result.current.deleteDialog.confirm());
      expect(container.deleteBankAccount.execute).toHaveBeenCalledWith('a1');
      expect(invalidate).toHaveBeenCalledWith({ queryKey: ['bank-accounts'] });
      await waitFor(() => expect(queryClient.getQueryData(['bank-account', 'a1'])).toBeUndefined());
      expect(queryClient.getQueryData(['cards', 'a1', { page: 1 }])).toBeUndefined();
      expect(container.getBankAccount.execute).toHaveBeenCalledTimes(1);
      expect(navigationState.router.replace).toHaveBeenCalledWith('/accounts');
      const { useLiveRegionStore } =
        await import('@/shared/presentation/components/live-region.store');
      expect(useLiveRegionStore.getState().message).toBe('Conta excluída.');
    });

    it('keeps the dialog open with the in-use message on AccountInUseError', async () => {
      const container = makeContainer({
        deleteBankAccount: { execute: vi.fn().mockRejectedValue(new AccountInUseError()) },
      });
      const { result } = await open(container);
      await act(() => result.current.deleteDialog.confirm());
      await waitFor(() =>
        expect(result.current.deleteDialog.errorKey).toBe('accounts.detail.inUse'),
      );
      expect(result.current.deleteDialog.isOpen).toBe(true);
      expect(navigationState.router.replace).not.toHaveBeenCalled();
    });

    it('shows a generic message for other errors, and clears it when reopened', async () => {
      const container = makeContainer({
        deleteBankAccount: { execute: vi.fn().mockRejectedValue(new NetworkError()) },
      });
      const { result } = await open(container);
      await act(() => result.current.deleteDialog.confirm());
      await waitFor(() => expect(result.current.deleteDialog.errorKey).toBe('errors.network'));
      act(() => result.current.deleteDialog.onOpenChange(false));
      act(() => result.current.deleteDialog.onOpenChange(true));
      expect(result.current.deleteDialog.errorKey).toBeNull();
    });
  });
});

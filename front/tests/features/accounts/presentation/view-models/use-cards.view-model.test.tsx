import { act, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useCardsViewModel } from '@/features/accounts/presentation/view-models/use-cards.view-model';
import { NetworkError } from '@/shared/domain/app-error';
import { pageOf, virtual } from '../../../../support/accounts-fakes';
import { navigationState, setSearch } from '../../../../support/navigation';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

const second = { ...virtual, id: 'c2', lastDigits: '1111', nickname: null };

describe('useCardsViewModel', () => {
  it('lists the cards of the account, paged by ?cardsPage', async () => {
    setSearch('cardsPage=2');
    const execute = vi.fn(async () => pageOf([virtual], { page: 2, totalPages: 2 }));
    const { result, queryClient } = renderHookWithProviders(() => useCardsViewModel('a1'), {
      container: makeContainer({ listCards: { execute } }),
    });
    expect(result.current.state).toBe('loading');
    await waitFor(() => expect(result.current.state).toBe('ready'));
    expect(execute).toHaveBeenCalledWith('a1', { page: 2 });
    expect(queryClient.getQueryData(['cards', 'a1', { page: 2 }])).toBeDefined();
    expect(result.current.items).toEqual([virtual]);
    expect(result.current.page).toBe(2);
    expect(result.current.totalPages).toBe(2);
  });

  it('is empty without cards, and errors with a message key and a retry', async () => {
    const empty = renderHookWithProviders(() => useCardsViewModel('a1'), {
      container: makeContainer({ listCards: { execute: vi.fn(async () => pageOf([])) } }),
    });
    await waitFor(() => expect(empty.result.current.state).toBe('empty'));

    const execute = vi
      .fn()
      .mockRejectedValueOnce(new NetworkError())
      .mockResolvedValue(pageOf([virtual]));
    const broken = renderHookWithProviders(() => useCardsViewModel('a1'), {
      container: makeContainer({ listCards: { execute } }),
    });
    await waitFor(() => expect(broken.result.current.state).toBe('error'));
    expect(broken.result.current.errorKey).toBe('errors.network');
    broken.result.current.retry();
    await waitFor(() => expect(broken.result.current.state).toBe('ready'));
  });

  describe('delete', () => {
    const open = async (options: Parameters<typeof makeContainer>[0] = {}) => {
      const rendered = renderHookWithProviders(() => useCardsViewModel('a1'), {
        container: makeContainer(options),
      });
      await waitFor(() => expect(rendered.result.current.state).toBe('ready'));
      act(() => rendered.result.current.askToDelete(virtual));
      expect(rendered.result.current.deleteDialog.isOpen).toBe(true);
      expect(rendered.result.current.deleteDialog.card).toEqual(virtual);
      return rendered;
    };

    it('deletes, invalidates the cards of the account, announces, closes and asks for the heading focus', async () => {
      const { result, queryClient, container } = await open();
      const invalidate = vi.spyOn(queryClient, 'invalidateQueries');
      const before = result.current.headingFocusToken;
      await act(() => result.current.deleteDialog.confirm());
      expect(container.deleteCard.execute).toHaveBeenCalledWith('c1');
      expect(invalidate).toHaveBeenCalledWith({ queryKey: ['cards', 'a1'] });
      expect(result.current.deleteDialog.isOpen).toBe(false);
      expect(result.current.headingFocusToken).toBeGreaterThan(before);
      const { useLiveRegionStore } =
        await import('@/shared/presentation/components/live-region.store');
      expect(useLiveRegionStore.getState().message).toBe('Cartão excluído.');
    });

    it('goes back one page when the last item of the last page is deleted', async () => {
      setSearch('cardsPage=2');
      navigationState.pathname = '/accounts/a1';
      const { result } = await open({
        listCards: { execute: vi.fn(async () => pageOf([virtual], { page: 2, totalPages: 2 })) },
      });
      await act(() => result.current.deleteDialog.confirm());
      expect(navigationState.router.replace).toHaveBeenCalledWith('/accounts/a1');
    });

    it('does not change page when other cards remain on it', async () => {
      setSearch('cardsPage=2');
      const { result } = await open({
        listCards: {
          execute: vi.fn(async () => pageOf([virtual, second], { page: 2, totalPages: 2 })),
        },
      });
      await act(() => result.current.deleteDialog.confirm());
      expect(navigationState.router.replace).not.toHaveBeenCalled();
    });

    it('keeps the dialog open with an error message when core refuses', async () => {
      const { result } = await open({
        deleteCard: { execute: vi.fn().mockRejectedValue(new NetworkError()) },
      });
      await act(() => result.current.deleteDialog.confirm());
      expect(result.current.deleteDialog.isOpen).toBe(true);
      await waitFor(() => expect(result.current.deleteDialog.errorKey).toBe('errors.network'));
    });
  });

  it('opens the add and edit dialogs', async () => {
    const { result } = renderHookWithProviders(() => useCardsViewModel('a1'));
    await waitFor(() => expect(result.current.state).toBe('ready'));
    expect(result.current.cardDialog).toBeNull();
    act(() => result.current.openAdd());
    expect(result.current.cardDialog).toEqual({ mode: 'create' });
    act(() => result.current.closeCardDialog());
    expect(result.current.cardDialog).toBeNull();
    act(() => result.current.openEdit(virtual));
    expect(result.current.cardDialog).toEqual({ mode: 'edit', card: virtual });
  });
});

import { act } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { DuplicateCardDigitsError } from '@/features/accounts/domain/errors/account-errors';
import { useCardFormViewModel } from '@/features/accounts/presentation/view-models/use-card-form.view-model';
import { ValidationError } from '@/shared/domain/app-error';
import { virtual } from '../../../../support/accounts-fakes';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

const fill = (result: { current: ReturnType<typeof useCardFormViewModel> }, digits: string) =>
  act(() => result.current.form.setValue('lastDigits', digits));

describe('useCardFormViewModel', () => {
  it('creates a card, invalidates the account cards, announces and calls onDone', async () => {
    const onDone = vi.fn();
    const { result, container, queryClient } = renderHookWithProviders(() =>
      useCardFormViewModel({ accountId: 'a1', onDone }),
    );
    const invalidate = vi.spyOn(queryClient, 'invalidateQueries');
    fill(result, '9420');
    await act(() => result.current.onSubmit());
    expect(container.createCard.execute).toHaveBeenCalledWith('a1', {
      lastDigits: '9420',
      nickname: '',
    });
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['cards', 'a1'] });
    expect(onDone).toHaveBeenCalledTimes(1);
    const { useLiveRegionStore } =
      await import('@/shared/presentation/components/live-region.store');
    expect(useLiveRegionStore.getState().message).toBe('Cartão adicionado.');
  });

  it('edits a prefilled card sending every field', async () => {
    const onDone = vi.fn();
    const { result, container } = renderHookWithProviders(() =>
      useCardFormViewModel({ accountId: 'a1', card: virtual, onDone }),
    );
    expect(result.current.form.getValues()).toEqual({ lastDigits: '9420', nickname: 'Virtual' });
    act(() => result.current.form.setValue('nickname', ''));
    await act(() => result.current.onSubmit());
    expect(container.updateCard.execute).toHaveBeenCalledWith('c1', {
      lastDigits: '9420',
      nickname: '',
    });
    expect(onDone).toHaveBeenCalled();
    const { useLiveRegionStore } =
      await import('@/shared/presentation/components/live-region.store');
    expect(useLiveRegionStore.getState().message).toBe('Cartão atualizado.');
  });

  it('validates before calling the use case and keeps the dialog open', async () => {
    const onDone = vi.fn();
    const { result, container } = renderHookWithProviders(() =>
      useCardFormViewModel({ accountId: 'a1', onDone }),
    );
    fill(result, '12');
    await act(() => result.current.onSubmit());
    expect(container.createCard.execute).not.toHaveBeenCalled();
    expect(result.current.fieldErrors).toEqual([
      { name: 'lastDigits', messageKey: 'validation.lastDigits' },
    ]);
    expect(onDone).not.toHaveBeenCalled();
  });

  it('puts duplicate digits on the lastDigits field', async () => {
    const onDone = vi.fn();
    const { result } = renderHookWithProviders(
      () => useCardFormViewModel({ accountId: 'a1', onDone }),
      {
        container: makeContainer({
          createCard: { execute: vi.fn().mockRejectedValue(new DuplicateCardDigitsError()) },
        }),
      },
    );
    fill(result, '9420');
    await act(() => result.current.onSubmit());
    expect(result.current.form.formState.errors.lastDigits?.message).toBe(
      'accounts.cards.duplicate',
    );
    expect(result.current.fieldErrors).toEqual([
      { name: 'lastDigits', messageKey: 'accounts.cards.duplicate' },
    ]);
    expect(result.current.rootError).toBeNull();
    expect(onDone).not.toHaveBeenCalled();
  });

  it('shows other server errors as the root error', async () => {
    const { result } = renderHookWithProviders(
      () => useCardFormViewModel({ accountId: 'a1', onDone: vi.fn() }),
      {
        container: makeContainer({
          createCard: { execute: vi.fn().mockRejectedValue(new ValidationError()) },
        }),
      },
    );
    fill(result, '9420');
    await act(() => result.current.onSubmit());
    expect(result.current.rootError).toEqual({ key: 'errors.validation' });
  });
});

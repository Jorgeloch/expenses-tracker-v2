import { act, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { useBankAccountFormViewModel } from '@/features/accounts/presentation/view-models/use-bank-account-form.view-model';
import { NotFoundError, ValidationError } from '@/shared/domain/app-error';
import { pessoal } from '../../../../support/accounts-fakes';
import { navigationState } from '../../../../support/navigation';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

type Hook = ReturnType<typeof useBankAccountFormViewModel>;
const fill = (result: { current: Hook }, values: Record<string, string>) =>
  act(() => {
    for (const [name, value] of Object.entries(values)) {
      result.current.form.setValue(name as 'bankCode', value);
    }
  });
const ready = (result: { current: Hook }) =>
  waitFor(() => expect(result.current.state).toBe('ready'));

afterEach(() => vi.useRealTimers());

describe('useBankAccountFormViewModel (create)', () => {
  it('loads the banks, then is ready with empty fields', async () => {
    const { result } = renderHookWithProviders(() =>
      useBankAccountFormViewModel({ mode: 'create' }),
    );
    expect(result.current.state).toBe('loading');
    await ready(result);
    expect(result.current.banks.map((b) => b.code)).toEqual(['nubank', 'inter']);
    expect(result.current.form.getValues()).toEqual({
      bankCode: '',
      nickname: '',
      closingDay: '',
      dueDay: '',
    });
  });

  it('creates, seeds the detail cache, invalidates the list, announces and goes to the detail', async () => {
    const { result, container, queryClient } = renderHookWithProviders(() =>
      useBankAccountFormViewModel({ mode: 'create' }),
    );
    await ready(result);
    const invalidate = vi.spyOn(queryClient, 'invalidateQueries');
    fill(result, { bankCode: 'nubank', nickname: 'Pessoal', closingDay: '1', dueDay: '9' });
    await act(() => result.current.onSubmit());
    expect(container.createBankAccount.execute).toHaveBeenCalledWith({
      bankCode: 'nubank',
      nickname: 'Pessoal',
      closingDay: 1,
      dueDay: 9,
    });
    expect(queryClient.getQueryData(['bank-account', 'a1'])).toEqual(pessoal);
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['bank-accounts'] });
    expect(navigationState.router.replace).toHaveBeenCalledWith('/accounts/a1');
    const { useLiveRegionStore } =
      await import('@/shared/presentation/components/live-region.store');
    expect(useLiveRegionStore.getState().message).toBe('Conta criada.');
  });

  it('shows field errors and does not call the use case when invalid', async () => {
    const { result, container } = renderHookWithProviders(() =>
      useBankAccountFormViewModel({ mode: 'create' }),
    );
    await ready(result);
    fill(result, { closingDay: '40' });
    await act(() => result.current.onSubmit());
    expect(container.createBankAccount.execute).not.toHaveBeenCalled();
    expect(result.current.fieldErrors).toEqual([
      { name: 'bankCode', messageKey: 'validation.required' },
      { name: 'closingDay', messageKey: 'validation.day.range' },
      { name: 'dueDay', messageKey: 'validation.required' },
    ]);
    expect(result.current.showSummary).toBe(true);
  });

  it('maps a 422 to the generic validation root error and stays on the page', async () => {
    const { result } = renderHookWithProviders(
      () => useBankAccountFormViewModel({ mode: 'create' }),
      {
        container: makeContainer({
          createBankAccount: { execute: vi.fn().mockRejectedValue(new ValidationError()) },
        }),
      },
    );
    await ready(result);
    fill(result, { bankCode: 'nubank', closingDay: '1', dueDay: '9' });
    await act(() => result.current.onSubmit());
    expect(result.current.rootError).toEqual({ key: 'errors.validation' });
    expect(navigationState.router.replace).not.toHaveBeenCalled();
  });

  it('gives a live example only while both days are valid', async () => {
    vi.useFakeTimers({ toFake: ['Date'], now: new Date('2026-12-10T15:00:00Z') });
    const { result } = renderHookWithProviders(() =>
      useBankAccountFormViewModel({ mode: 'create' }),
    );
    await vi.waitFor(() => expect(result.current.state).toBe('ready'));
    expect(result.current.example).toBeNull();
    fill(result, { closingDay: '25', dueDay: '5' });
    expect(result.current.example).toEqual({
      today: '2026-12-10',
      closesOn: '2026-12-25',
      dueOn: '2027-01-05',
    });
    fill(result, { closingDay: '32' });
    expect(result.current.example).toBeNull();
    fill(result, { closingDay: '', dueDay: '5' });
    expect(result.current.example).toBeNull();
  });
});

describe('useBankAccountFormViewModel (edit)', () => {
  it('prefills from the account and shows the bank name read-only', async () => {
    const { result, container } = renderHookWithProviders(() =>
      useBankAccountFormViewModel({ mode: 'edit', id: 'a1' }),
    );
    expect(result.current.state).toBe('loading');
    await ready(result);
    expect(container.getBankAccount.execute).toHaveBeenCalledWith('a1');
    expect(result.current.form.getValues()).toMatchObject({
      nickname: 'Pessoal',
      closingDay: '1',
      dueDay: '9',
    });
    expect(result.current.bankName).toBe('Nubank');
  });

  it('sends every editable field and goes back to the detail', async () => {
    const { result, container, queryClient } = renderHookWithProviders(() =>
      useBankAccountFormViewModel({ mode: 'edit', id: 'a1' }),
    );
    await ready(result);
    const invalidate = vi.spyOn(queryClient, 'invalidateQueries');
    fill(result, { dueDay: '10' });
    await act(() => result.current.onSubmit());
    expect(container.updateBankAccount.execute).toHaveBeenCalledWith('a1', {
      nickname: 'Pessoal',
      closingDay: 1,
      dueDay: 10,
    });
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['bank-accounts'] });
    expect(navigationState.router.replace).toHaveBeenCalledWith('/accounts/a1');
    const { useLiveRegionStore } =
      await import('@/shared/presentation/components/live-region.store');
    expect(useLiveRegionStore.getState().message).toBe('Conta atualizada.');
  });

  it('is notFound when core says 404', async () => {
    const { result } = renderHookWithProviders(
      () => useBankAccountFormViewModel({ mode: 'edit', id: 'zzz' }),
      {
        container: makeContainer({
          getBankAccount: { execute: vi.fn().mockRejectedValue(new NotFoundError()) },
        }),
      },
    );
    await waitFor(() => expect(result.current.state).toBe('notFound'));
  });
});

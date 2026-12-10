import { act } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useRegisterViewModel } from '@/features/auth/presentation/view-models/use-register.view-model';
import { ConflictError, ValidationError } from '@/shared/domain/app-error';
import { navigationState, setSearch } from '../../../../support/navigation';
import { maria } from '../../../../support/fakes';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

const fill = (result: { current: ReturnType<typeof useRegisterViewModel> }) =>
  act(() => {
    result.current.form.setValue('name', 'Maria');
    result.current.form.setValue('email', 'maria@example.test');
    result.current.form.setValue('password', 'abcdefgh');
  });

describe('useRegisterViewModel', () => {
  it('reports field errors without calling the use case', async () => {
    const { result, container } = renderHookWithProviders(() => useRegisterViewModel());
    await act(() => result.current.onSubmit());
    expect(container.registerUser.execute).not.toHaveBeenCalled();
    expect(result.current.fieldErrors.map((e) => e.name)).toEqual(['name', 'email', 'password']);
  });
  it('rejects a short password with its key', async () => {
    const { result } = renderHookWithProviders(() => useRegisterViewModel());
    fill(result);
    act(() => result.current.form.setValue('password', 'short'));
    await act(() => result.current.onSubmit());
    expect(result.current.form.formState.errors.password?.message).toBe(
      'validation.password.tooShort',
    );
  });
  it('on success sets the me cache and goes to a safe next or /', async () => {
    setSearch('next=%2Fexpenses');
    const { result, queryClient } = renderHookWithProviders(() => useRegisterViewModel());
    fill(result);
    await act(() => result.current.onSubmit());
    expect(queryClient.getQueryData(['me'])).toEqual(maria);
    expect(navigationState.router.replace).toHaveBeenCalledWith('/expenses');
  });
  it('maps a 409 to the email field, not to a root error', async () => {
    const { result } = renderHookWithProviders(() => useRegisterViewModel(), {
      container: makeContainer({
        registerUser: { execute: vi.fn().mockRejectedValue(new ConflictError()) },
      }),
    });
    fill(result);
    await act(() => result.current.onSubmit());
    expect(result.current.form.formState.errors.email?.message).toBe('errors.emailTaken');
    expect(result.current.rootError).toBeNull();
    expect(result.current.fieldErrors).toContainEqual({
      name: 'email',
      messageKey: 'errors.emailTaken',
    });
  });
  it('maps a 422 to the generic validation root error', async () => {
    const { result } = renderHookWithProviders(() => useRegisterViewModel(), {
      container: makeContainer({
        registerUser: { execute: vi.fn().mockRejectedValue(new ValidationError()) },
      }),
    });
    fill(result);
    await act(() => result.current.onSubmit());
    expect(result.current.rootError).toEqual({ key: 'errors.validation' });
  });
});

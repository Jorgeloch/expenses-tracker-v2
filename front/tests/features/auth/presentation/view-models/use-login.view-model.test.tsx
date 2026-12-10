import { act, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { useLoginViewModel } from '@/features/auth/presentation/view-models/use-login.view-model';
import { InvalidCredentialsError, RateLimitedError } from '@/shared/domain/app-error';
import { navigationState, setSearch } from '../../../../support/navigation';
import { maria } from '../../../../support/fakes';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

const fill = (
  result: { current: ReturnType<typeof useLoginViewModel> },
  email = 'maria@example.test',
  password = 'secret-pass',
) =>
  act(() => {
    result.current.form.setValue('email', email);
    result.current.form.setValue('password', password);
  });

afterEach(() => vi.useRealTimers());

describe('useLoginViewModel', () => {
  it('reports field errors without calling the use case', async () => {
    const { result, container } = renderHookWithProviders(() => useLoginViewModel());
    await act(() => result.current.onSubmit());
    expect(container.loginUser.execute).not.toHaveBeenCalled();
    expect(result.current.form.formState.errors.email?.message).toBe('validation.required');
    expect(result.current.fieldErrors).toEqual([
      { name: 'email', messageKey: 'validation.required' },
      { name: 'password', messageKey: 'validation.required' },
    ]);
    expect(result.current.showSummary).toBe(true);
  });
  it('is submitting while the use case runs', async () => {
    let resolve: (u: typeof maria) => void = () => undefined;
    const execute = vi.fn(() => new Promise<typeof maria>((r) => (resolve = r)));
    const { result } = renderHookWithProviders(() => useLoginViewModel(), {
      container: makeContainer({ loginUser: { execute } }),
    });
    fill(result);
    let submit: Promise<void> = Promise.resolve();
    act(() => {
      submit = result.current.onSubmit();
    });
    await waitFor(() => expect(result.current.isSubmitting).toBe(true));
    await act(async () => {
      resolve(maria);
      await submit;
    });
    expect(result.current.isSubmitting).toBe(false);
  });
  it('on success sets the me cache and goes home', async () => {
    const { result, queryClient } = renderHookWithProviders(() => useLoginViewModel());
    fill(result);
    await act(() => result.current.onSubmit());
    expect(queryClient.getQueryData(['me'])).toEqual(maria);
    expect(navigationState.router.replace).toHaveBeenCalledWith('/');
  });
  it('honours a same-origin next', async () => {
    setSearch('next=%2Fexpenses%3Ftab%3Da');
    const { result } = renderHookWithProviders(() => useLoginViewModel());
    fill(result);
    await act(() => result.current.onSubmit());
    expect(navigationState.router.replace).toHaveBeenCalledWith('/expenses?tab=a');
  });
  it.each(['//evil.example', 'https://evil.example', '/\\evil'])(
    'ignores the unsafe next %s',
    async (next) => {
      setSearch(`next=${encodeURIComponent(next)}`);
      const { result } = renderHookWithProviders(() => useLoginViewModel());
      fill(result);
      await act(() => result.current.onSubmit());
      expect(navigationState.router.replace).toHaveBeenCalledWith('/');
    },
  );
  it('maps a 401 to the invalid credentials root error', async () => {
    const { result } = renderHookWithProviders(() => useLoginViewModel(), {
      container: makeContainer({
        loginUser: { execute: vi.fn().mockRejectedValue(new InvalidCredentialsError()) },
      }),
    });
    fill(result);
    await act(() => result.current.onSubmit());
    expect(result.current.rootError).toEqual({ key: 'errors.invalidCredentials' });
    expect(result.current.showSummary).toBe(true);
    expect(navigationState.router.replace).not.toHaveBeenCalled();
  });
  it('clears the root error on the next attempt', async () => {
    const execute = vi
      .fn()
      .mockRejectedValueOnce(new InvalidCredentialsError())
      .mockResolvedValue(maria);
    const { result } = renderHookWithProviders(() => useLoginViewModel(), {
      container: makeContainer({ loginUser: { execute } }),
    });
    fill(result);
    await act(() => result.current.onSubmit());
    expect(result.current.rootError).not.toBeNull();
    await act(() => result.current.onSubmit());
    expect(result.current.rootError).toBeNull();
  });
  it('on 429 shows the wait in minutes and locks submit until it passes', async () => {
    vi.useFakeTimers();
    const { result } = renderHookWithProviders(() => useLoginViewModel(), {
      container: makeContainer({
        loginUser: { execute: vi.fn().mockRejectedValue(new RateLimitedError(90)) },
      }),
    });
    fill(result);
    await act(() => result.current.onSubmit());
    expect(result.current.rootError).toMatchObject({
      key: 'errors.tooManyAttempts',
      values: { minutes: 2 },
    });
    expect(result.current.isLocked).toBe(true);
    act(() => {
      vi.advanceTimersByTime(89_000);
    });
    expect(result.current.isLocked).toBe(true);
    act(() => {
      vi.advanceTimersByTime(2_000);
    });
    expect(result.current.isLocked).toBe(false);
  });
  it('flags the expired reason', () => {
    setSearch('reason=expired');
    const { result } = renderHookWithProviders(() => useLoginViewModel());
    expect(result.current.expired).toBe(true);
  });
  it('is not expired by default', () => {
    const { result } = renderHookWithProviders(() => useLoginViewModel());
    expect(result.current.expired).toBe(false);
  });
});

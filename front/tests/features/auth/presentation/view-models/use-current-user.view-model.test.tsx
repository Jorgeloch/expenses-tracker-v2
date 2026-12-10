import { waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useCurrentUserViewModel } from '@/features/auth/presentation/view-models/use-current-user.view-model';
import { SessionExpiredError } from '@/shared/domain/app-error';
import { maria } from '../../../../support/fakes';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

describe('useCurrentUserViewModel', () => {
  it('loads the user into the me cache', async () => {
    const { result, queryClient } = renderHookWithProviders(() => useCurrentUserViewModel());
    expect(result.current.isLoading).toBe(true);
    await waitFor(() => expect(result.current.user).toEqual(maria));
    expect(queryClient.getQueryData(['me'])).toEqual(maria);
  });
  it('calls the use case once', async () => {
    const { result, container } = renderHookWithProviders(() => useCurrentUserViewModel());
    await waitFor(() => expect(result.current.user).toBeDefined());
    expect(container.getCurrentUser.execute).toHaveBeenCalledTimes(1);
  });
  it('exposes errors, and reports an expired session to the global handler', async () => {
    const onSessionExpired = vi.fn();
    const { result } = renderHookWithProviders(() => useCurrentUserViewModel(), {
      onSessionExpired,
      container: makeContainer({
        getCurrentUser: { execute: vi.fn().mockRejectedValue(new SessionExpiredError()) },
      }),
    });
    await waitFor(() => expect(result.current.error).toBeInstanceOf(SessionExpiredError));
    expect(onSessionExpired).toHaveBeenCalledTimes(1);
  });
});

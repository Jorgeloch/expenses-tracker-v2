import { act } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useLogoutViewModel } from '@/features/auth/presentation/view-models/use-logout.view-model';
import { NetworkError } from '@/shared/domain/app-error';
import { navigationState } from '../../../../support/navigation';
import { maria } from '../../../../support/fakes';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

describe('useLogoutViewModel', () => {
  it('logs out, clears the cache and goes to /login', async () => {
    const { result, container, queryClient } = renderHookWithProviders(() => useLogoutViewModel());
    queryClient.setQueryData(['me'], maria);
    await act(() => result.current.logout());
    expect(container.logoutUser.execute).toHaveBeenCalled();
    expect(queryClient.getQueryData(['me'])).toBeUndefined();
    expect(navigationState.router.replace).toHaveBeenCalledWith('/login');
  });
  it('clears and navigates even when the call fails', async () => {
    const { result, queryClient } = renderHookWithProviders(() => useLogoutViewModel(), {
      container: makeContainer({
        logoutUser: { execute: vi.fn().mockRejectedValue(new NetworkError()) },
      }),
    });
    queryClient.setQueryData(['me'], maria);
    await act(() => result.current.logout());
    expect(queryClient.getQueryData(['me'])).toBeUndefined();
    expect(navigationState.router.replace).toHaveBeenCalledWith('/login');
  });
});

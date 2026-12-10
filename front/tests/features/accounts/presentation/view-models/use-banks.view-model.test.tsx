import { waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useBanksViewModel } from '@/features/accounts/presentation/view-models/use-banks.view-model';
import { NetworkError } from '@/shared/domain/app-error';
import { inter, nubank } from '../../../../support/accounts-fakes';
import { makeContainer, renderHookWithProviders } from '../../../../support/render';

describe('useBanksViewModel', () => {
  it('loads the banks once and looks a name up by code', async () => {
    const { result, container } = renderHookWithProviders(() => useBanksViewModel());
    expect(result.current.isLoading).toBe(true);
    await waitFor(() => expect(result.current.isLoading).toBe(false));
    expect(result.current.banks).toEqual([nubank, inter]);
    expect(result.current.nameOf('inter')).toBe('Inter');
    expect(result.current.nameOf('unknown')).toBe('unknown');
    expect(container.listBanks.execute).toHaveBeenCalledTimes(1);
  });

  it('caches the list for the session (infinite stale time)', async () => {
    const { result, queryClient } = renderHookWithProviders(() => useBanksViewModel());
    await waitFor(() => expect(result.current.isLoading).toBe(false));
    expect(
      queryClient
        .getQueryCache()
        .find({ queryKey: ['banks'] })
        ?.isStale(),
    ).toBe(false);
  });

  it('reports an error and can retry', async () => {
    const execute = vi.fn().mockRejectedValueOnce(new NetworkError()).mockResolvedValue([nubank]);
    const { result } = renderHookWithProviders(() => useBanksViewModel(), {
      container: makeContainer({ listBanks: { execute } }),
    });
    await waitFor(() => expect(result.current.error).toBeInstanceOf(NetworkError));
    await result.current.refetch();
    await waitFor(() => expect(result.current.banks).toEqual([nubank]));
  });
});

'use client';

import { useQuery } from '@tanstack/react-query';
import { useContainer } from '@/shared/di/container-context';
import { queryKeys } from '../query-keys';

/** The banks are a fixed list: loaded once and cached for the whole session. */
export function useBanksViewModel() {
  const { listBanks } = useContainer();
  const query = useQuery({
    queryKey: queryKeys.banks,
    queryFn: () => listBanks.execute(),
    staleTime: Infinity,
  });
  const banks = query.data ?? [];
  return {
    banks,
    nameOf: (code: string) => banks.find((bank) => bank.code === code)?.name ?? code,
    isLoading: query.isPending,
    error: query.error,
    refetch: query.refetch,
  };
}

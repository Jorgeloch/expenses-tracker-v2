'use client';

import { useQuery } from '@tanstack/react-query';
import { useContainer } from '@/shared/di/container-context';

/** Session state is the `['me']` cache: the browser holds no token (ADR 0026). */
export function useCurrentUserViewModel() {
  const { getCurrentUser } = useContainer();
  const query = useQuery({ queryKey: ['me'], queryFn: () => getCurrentUser.execute() });
  return {
    user: query.data,
    isLoading: query.isPending,
    error: query.error,
    refetch: query.refetch,
  };
}

'use client';

import { useQueryClient } from '@tanstack/react-query';
import { useRouter } from 'next/navigation';
import { useCallback, useState } from 'react';
import { useContainer } from '@/shared/di/container-context';

export function useLogoutViewModel() {
  const { logoutUser } = useContainer();
  const queryClient = useQueryClient();
  const router = useRouter();
  const [isPending, setPending] = useState(false);

  const logout = useCallback(async () => {
    setPending(true);
    try {
      await logoutUser.execute();
    } catch {
      // The BFF deletes the cookies whatever core answers; the client leaves anyway.
    } finally {
      queryClient.clear();
      router.replace('/login');
      setPending(false);
    }
  }, [logoutUser, queryClient, router]);

  return { logout, isPending };
}

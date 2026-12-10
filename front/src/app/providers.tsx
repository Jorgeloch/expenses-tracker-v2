'use client';

import { QueryClientProvider } from '@tanstack/react-query';
import { ThemeProvider } from 'next-themes';
import { useRouter } from 'next/navigation';
import { useEffect, useState, type ReactNode } from 'react';
import { LiveRegion } from '@/shared/presentation/components/live-region';
import { createQueryClient } from '@/shared/presentation/query/query-client';

const SESSION_EXPIRED_EVENT = 'et:session-expired';

export function Providers({ nonce, children }: { nonce: string | undefined; children: ReactNode }) {
  const router = useRouter();
  const [queryClient] = useState(() =>
    createQueryClient({
      onSessionExpired: () => window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT)),
    }),
  );
  useEffect(() => {
    const onExpired = () => {
      // The BFF already deleted the cookies; drop the cached data and sign in again.
      queryClient.clear();
      router.replace('/login?reason=expired');
    };
    window.addEventListener(SESSION_EXPIRED_EVENT, onExpired);
    return () => window.removeEventListener(SESSION_EXPIRED_EVENT, onExpired);
  }, [queryClient, router]);
  return (
    <ThemeProvider
      attribute="class"
      defaultTheme="system"
      enableSystem
      nonce={nonce}
      disableTransitionOnChange
    >
      <QueryClientProvider client={queryClient}>
        {children}
        <LiveRegion />
      </QueryClientProvider>
    </ThemeProvider>
  );
}

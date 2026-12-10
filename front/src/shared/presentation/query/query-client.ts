import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query';
import { SessionExpiredError, isAppError } from '@/shared/domain/app-error';

const TRANSIENT_KINDS = new Set(['unavailable', 'network', 'unexpected']);

export function createQueryClient(options: { onSessionExpired: () => void }): QueryClient {
  const handle = (error: unknown) => {
    if (error instanceof SessionExpiredError) options.onSessionExpired();
  };
  return new QueryClient({
    queryCache: new QueryCache({ onError: handle }),
    mutationCache: new MutationCache({ onError: handle }),
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        refetchOnWindowFocus: false,
        // Client errors (4xx) never improve by retrying; transient ones get one more try.
        retry: (failureCount, error) =>
          failureCount < 1 && (!isAppError(error) || TRANSIENT_KINDS.has(error.kind)),
      },
      mutations: { retry: false },
    },
  });
}

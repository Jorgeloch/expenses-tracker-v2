import { MutationObserver } from '@tanstack/react-query';
import { describe, expect, it, vi } from 'vitest';
import { SessionExpiredError, ValidationError, UnavailableError } from '@/shared/domain/app-error';
import { createQueryClient } from '@/shared/presentation/query/query-client';

describe('createQueryClient', () => {
  it('does not retry 4xx errors', async () => {
    const client = createQueryClient({ onSessionExpired: vi.fn() });
    const queryFn = vi.fn().mockRejectedValue(new ValidationError());
    await expect(
      client.fetchQuery({ queryKey: ['a'], queryFn, retryDelay: 0 }),
    ).rejects.toBeInstanceOf(ValidationError);
    expect(queryFn).toHaveBeenCalledTimes(1);
  });
  it('retries transient failures once', async () => {
    const client = createQueryClient({ onSessionExpired: vi.fn() });
    const queryFn = vi.fn().mockRejectedValue(new UnavailableError());
    await expect(
      client.fetchQuery({ queryKey: ['b'], queryFn, retryDelay: 0 }),
    ).rejects.toBeInstanceOf(UnavailableError);
    expect(queryFn).toHaveBeenCalledTimes(2);
  });
  it('has a 30 s stale time and no mutation retry', () => {
    const client = createQueryClient({ onSessionExpired: vi.fn() });
    expect(client.getDefaultOptions().queries?.staleTime).toBe(30_000);
    expect(client.getDefaultOptions().mutations?.retry).toBe(false);
  });
  it('calls the handler once for a SessionExpiredError in a query', async () => {
    const onSessionExpired = vi.fn();
    const client = createQueryClient({ onSessionExpired });
    await client
      .fetchQuery({ queryKey: ['c'], queryFn: () => Promise.reject(new SessionExpiredError()) })
      .catch(() => undefined);
    expect(onSessionExpired).toHaveBeenCalledTimes(1);
  });
  it('calls the handler once for a SessionExpiredError in a mutation', async () => {
    const onSessionExpired = vi.fn();
    const client = createQueryClient({ onSessionExpired });
    const observer = new MutationObserver(client, {
      mutationFn: () => Promise.reject(new SessionExpiredError()),
    });
    await observer.mutate().catch(() => undefined);
    expect(onSessionExpired).toHaveBeenCalledTimes(1);
  });
  it('ignores other errors', async () => {
    const onSessionExpired = vi.fn();
    const client = createQueryClient({ onSessionExpired });
    await client
      .fetchQuery({ queryKey: ['d'], queryFn: () => Promise.reject(new ValidationError()) })
      .catch(() => undefined);
    expect(onSessionExpired).not.toHaveBeenCalled();
  });
});

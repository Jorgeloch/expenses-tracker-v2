import 'server-only';
import { createHash } from 'node:crypto';
import type { SessionTokens } from './session-cookies';

export type RefreshOutcome =
  | { kind: 'ok'; tokens: SessionTokens }
  | { kind: 'rejected' }
  | { kind: 'transient'; status: number; retryAfter?: string };

export interface RefreshCoordinator {
  refresh(refreshToken: string, ip: string | undefined): Promise<RefreshOutcome>;
  /** Evicts the cached result of a token (logout), so the old cookie can't be revived. */
  forget(refreshToken: string): void;
}

const RESULT_TTL_MS = 30_000;

/**
 * ADR 0026: refreshes are single-flight per refresh token, and a successful result is kept 30 s
 * so a request that left the browser with the old cookie gets the same new tokens instead of
 * tripping core's reuse detection. Failures are never cached. One process only.
 */
export function createRefreshCoordinator(deps: {
  refresh: (refreshToken: string, ip: string | undefined) => Promise<RefreshOutcome>;
  now: () => Date;
}): RefreshCoordinator {
  const inFlight = new Map<string, Promise<RefreshOutcome>>();
  const finished = new Map<string, { outcome: RefreshOutcome; at: number }>();

  const keyOf = (token: string) => createHash('sha256').update(token).digest('hex');

  return {
    forget(refreshToken) {
      finished.delete(keyOf(refreshToken));
    },
    refresh(refreshToken, ip) {
      const key = keyOf(refreshToken);
      const now = deps.now().getTime();
      for (const [k, entry] of finished) if (now - entry.at >= RESULT_TTL_MS) finished.delete(k);

      const cached = finished.get(key);
      if (cached) return Promise.resolve(cached.outcome);
      const pending = inFlight.get(key);
      if (pending) return pending;

      const call = deps
        .refresh(refreshToken, ip)
        .then((outcome) => {
          if (outcome.kind === 'ok') finished.set(key, { outcome, at: deps.now().getTime() });
          return outcome;
        })
        .finally(() => inFlight.delete(key));
      inFlight.set(key, call);
      return call;
    },
  };
}

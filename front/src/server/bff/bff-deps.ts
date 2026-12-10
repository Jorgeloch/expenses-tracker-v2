import 'server-only';
import { readBffConfig } from './bff-config';
import { createCoreAuthClient } from './core-auth-client';
import type { BffDeps } from './deps';
import { createRefreshCoordinator } from './refresh-coordinator';

let cached: BffDeps | undefined;

/** Real dependencies for the route files; one coordinator per process (ADR 0026). */
export function getBffDeps(): BffDeps {
  if (cached) return cached;
  const config = readBffConfig();
  const now = () => new Date();
  const client = createCoreAuthClient({ fetch: (...a) => fetch(...a), config });
  cached = {
    fetch: (...a) => fetch(...a),
    config,
    now,
    coordinator: createRefreshCoordinator({ refresh: (t, ip) => client.refresh(t, ip), now }),
  };
  return cached;
}

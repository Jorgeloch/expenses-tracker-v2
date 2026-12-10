import 'server-only';
import type { BffConfig } from './bff-config';
import type { RefreshCoordinator } from './refresh-coordinator';

export interface BffDeps {
  fetch: typeof fetch;
  config: BffConfig;
  now: () => Date;
  coordinator: RefreshCoordinator;
}

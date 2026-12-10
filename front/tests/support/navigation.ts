import { vi } from 'vitest';

export const navigationState = {
  pathname: '/',
  search: new URLSearchParams(),
  router: {
    push: vi.fn(),
    replace: vi.fn(),
    back: vi.fn(),
    forward: vi.fn(),
    refresh: vi.fn(),
    prefetch: vi.fn(),
  },
};

export function resetNavigation() {
  navigationState.pathname = '/';
  navigationState.search = new URLSearchParams();
  for (const fn of Object.values(navigationState.router)) fn.mockReset();
}

export function setSearch(query: string) {
  navigationState.search = new URLSearchParams(query);
}

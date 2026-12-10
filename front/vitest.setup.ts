import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, beforeEach, vi } from 'vitest';
import { resetNavigation } from './tests/support/navigation';

vi.mock('next/navigation', async () => {
  const { navigationState } = await import('./tests/support/navigation');
  return {
    useRouter: () => navigationState.router,
    usePathname: () => navigationState.pathname,
    useSearchParams: () => navigationState.search,
  };
});

beforeEach(() => {
  resetNavigation();
  if (typeof window !== 'undefined') {
    window.localStorage.clear();
    document.documentElement.className = '';
    // jsdom has no matchMedia (next-themes and HeroUI read it).
    window.matchMedia ??= ((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      addListener: () => undefined,
      removeListener: () => undefined,
      dispatchEvent: () => false,
    })) as typeof window.matchMedia;
    window.HTMLElement.prototype.scrollIntoView ??= () => undefined;
  }
});

afterEach(() => cleanup());

import { create } from 'zustand';

interface ReturnToState {
  hrefs: Record<string, string>;
  /** A list screen records its own URL (with its page), so back links can return to it. */
  remember: (section: string, href: string) => void;
  /** The remembered URL, only if it is inside the section (starts with `fallback`). */
  hrefFor: (section: string, fallback: string) => string;
}

function resolve(hrefs: Record<string, string>, section: string, fallback: string): string {
  const href = hrefs[section];
  const inSection =
    href !== undefined &&
    (href === fallback || href.startsWith(`${fallback}?`) || href.startsWith(`${fallback}/`));
  return inSection ? href : fallback;
}

/** UI state only, in memory: after a reload the back links fall back to the section root. */
export const useReturnToStore = create<ReturnToState>((set, get) => ({
  hrefs: {},
  remember: (section, href) => set((s) => ({ hrefs: { ...s.hrefs, [section]: href } })),
  hrefFor: (section, fallback) => resolve(get().hrefs, section, fallback),
}));

/** The back-link target of a section, as a hook. */
export function useReturnTo(section: string, fallback: string): string {
  return useReturnToStore((s) => resolve(s.hrefs, section, fallback));
}

import AxeBuilder from '@axe-core/playwright';
import { expect, type Page } from '@playwright/test';

const TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];

export async function expectNoA11yViolations(page: Page) {
  // React Aria's LiveAnnouncer appends a speech-only `role="img"` node to its `role="log"` region
  // whose `aria-labelledby` target may already be gone, and removes it after a timeout. Axe reports
  // it as `role-img-alt`: a false positive, so only that transient node is excluded.
  const results = await new AxeBuilder({ page })
    .withTags(TAGS)
    .exclude('[role="log"][aria-live="assertive"] > [role="img"][aria-labelledby]')
    .analyze();
  const summary = results.violations.map((v) => ({
    id: v.id,
    impact: v.impact,
    nodes: v.nodes.map(
      (n) => `${n.target.join(' ')} :: ${n.html.slice(0, 120)} :: ${n.any[0]?.message ?? ''}`,
    ),
  }));
  expect(summary).toEqual([]);
}

export type Scheme = 'light' | 'dark';
export const SCHEMES: Scheme[] = ['light', 'dark'];

/** next-themes follows the system theme by default, so the colour scheme drives it. */
export async function useScheme(page: Page, scheme: Scheme) {
  // Reduced motion keeps overlays from being mid-fade when axe measures contrast.
  await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' });
}

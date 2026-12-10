'use client';

import { useLiveRegionStore } from './live-region.store';

/** The single polite live region for toasts and async status. Always in the DOM. */
export function LiveRegion() {
  const message = useLiveRegionStore((s) => s.message);
  return (
    <div role="status" aria-live="polite" aria-atomic="true" className="sr-only">
      {message}
    </div>
  );
}

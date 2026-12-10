'use client';

import { usePathname, useRouter, useSearchParams } from 'next/navigation';
import { useCallback, useEffect } from 'react';

// Core refuses page numbers above this (422), so a larger one is treated as malformed.
const MAX_PAGE = 1_000_000;

function readPage(raw: string | null): number | null {
  if (raw === null) return null;
  if (!/^[1-9][0-9]{0,6}$/.test(raw)) return Number.NaN;
  return Number(raw) <= MAX_PAGE ? Number(raw) : Number.NaN;
}

/**
 * The current page of a list, kept in the URL (`?page=` or a named param; ADR 0035).
 * A malformed value counts as page 1 and is removed from the URL; a value above the last
 * page (once `totalPages` is known) is replaced by the last page.
 */
export function usePageParam(totalPages: number | undefined, param = 'page') {
  const router = useRouter();
  const pathname = usePathname();
  const search = useSearchParams();
  const raw = readPage(search.get(param));
  const requested = raw === null || Number.isNaN(raw) ? 1 : raw;
  const known = totalPages !== undefined && totalPages >= 1;
  const page = known ? Math.min(requested, totalPages) : requested;

  const hrefFor = useCallback(
    (target: number) => {
      const params = new URLSearchParams(search.toString());
      if (target <= 1) params.delete(param);
      else params.set(param, String(target));
      const query = params.toString();
      return query ? `${pathname}?${query}` : pathname;
    },
    [search, param, pathname],
  );

  const malformed = raw !== null && Number.isNaN(raw);
  const outOfRange = known && requested > totalPages;
  useEffect(() => {
    if (malformed) router.replace(hrefFor(1));
    else if (outOfRange) router.replace(hrefFor(totalPages));
  }, [malformed, outOfRange, totalPages, router, hrefFor]);

  const goToPage = useCallback(
    (target: number, options: { replace?: boolean } = {}) => {
      if (options.replace) router.replace(hrefFor(target));
      else router.push(hrefFor(target));
    },
    [router, hrefFor],
  );

  return { page, goToPage };
}

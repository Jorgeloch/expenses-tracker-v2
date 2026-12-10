'use client';

import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { isCurrent, type NavItem } from '../navigation/nav-items';
import { MoreSheet } from './more-sheet';

const MAX_ITEMS = 5;

/** Phone navigation: at most five destinations, the rest under "Mais" (ADR 0030). */
export function BottomNav({ items, pathname }: { items: NavItem[]; pathname: string }) {
  const t = useTranslations('shell');
  const overflow = items.length > MAX_ITEMS;
  const visible = overflow ? items.slice(0, MAX_ITEMS - 1) : items;
  const rest = overflow ? items.slice(MAX_ITEMS - 1) : [];
  return (
    <nav
      aria-label={t('primaryNav')}
      className="fixed inset-x-0 bottom-0 z-20 border-t border-border bg-background pb-[env(safe-area-inset-bottom)] lg:hidden"
    >
      <ul className="flex items-stretch justify-around">
        {visible.map((item) => (
          <li key={item.key} className="flex-1">
            <Link
              href={item.href}
              aria-current={isCurrent(item, pathname) ? 'page' : undefined}
              className="flex min-h-14 min-w-11 flex-col items-center justify-center gap-0.5 text-xs aria-[current=page]:font-bold aria-[current=page]:text-accent"
            >
              <item.icon />
              <span>{item.label}</span>
            </Link>
          </li>
        ))}
        {overflow ? (
          <li className="flex flex-1 justify-center">
            <MoreSheet items={rest} pathname={pathname} />
          </li>
        ) : null}
      </ul>
    </nav>
  );
}

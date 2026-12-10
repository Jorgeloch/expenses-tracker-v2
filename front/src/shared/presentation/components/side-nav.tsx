'use client';

import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { isCurrent, type NavItem } from '../navigation/nav-items';

/** Desktop navigation from `lg`: same items and label as the bottom bar. */
export function SideNav({ items, pathname }: { items: NavItem[]; pathname: string }) {
  const t = useTranslations();
  return (
    <aside className="fixed inset-y-0 start-0 z-10 hidden w-60 flex-col gap-4 border-e border-border bg-background p-4 lg:flex">
      <p className="px-2 text-lg font-bold">{t('common.appName')}</p>
      <nav aria-label={t('shell.primaryNav')}>
        <ul className="flex flex-col gap-1">
          {items.map((item) => (
            <li key={item.key}>
              <Link
                href={item.href}
                aria-current={isCurrent(item, pathname) ? 'page' : undefined}
                className="flex min-h-11 items-center gap-3 rounded-lg px-3 hover:bg-default aria-[current=page]:bg-default aria-[current=page]:font-bold"
              >
                <item.icon />
                {item.label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
    </aside>
  );
}

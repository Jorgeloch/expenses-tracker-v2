'use client';

import { useTranslations } from 'next-intl';
import { usePathname } from 'next/navigation';
import type { ReactNode } from 'react';
import { useRouteFocus } from '../hooks/use-route-focus';
import { useNavItems } from '../navigation/use-nav-items';
import { BottomNav } from './bottom-nav';
import { SideNav } from './side-nav';
import { SkipLink } from './skip-link';
import { TopBar } from './top-bar';

/** Mobile first: top bar + bottom bar; from `lg` a sidebar replaces the bottom bar. */
export function AppShellView({
  accountMenu,
  children,
}: {
  accountMenu: ReactNode;
  children: ReactNode;
}) {
  const t = useTranslations('common');
  const pathname = usePathname();
  const items = useNavItems();
  useRouteFocus();
  return (
    <div className="min-h-dvh lg:ps-60">
      <SkipLink />
      <SideNav items={items} pathname={pathname} />
      <TopBar appName={t('appName')} accountMenu={accountMenu} />
      <main
        id="main"
        tabIndex={-1}
        className="mx-auto w-full max-w-5xl px-4 py-6 pb-24 focus:outline-none lg:pb-8"
      >
        {children}
      </main>
      <BottomNav items={items} pathname={pathname} />
    </div>
  );
}

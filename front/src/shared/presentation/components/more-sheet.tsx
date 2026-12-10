'use client';

import { Button, Drawer, useOverlayState } from '@heroui/react';
import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { isCurrent, type NavItem } from '../navigation/nav-items';
import { MoreIcon } from './icons';

/** "Mais": a bottom sheet with the destinations that don't fit the bottom bar. */
export function MoreSheet({ items, pathname }: { items: NavItem[]; pathname: string }) {
  const t = useTranslations('shell');
  const state = useOverlayState();
  return (
    <Drawer state={state}>
      <Button
        variant="ghost"
        className="flex min-h-14 min-w-11 flex-col items-center justify-center gap-0.5 text-xs"
      >
        <MoreIcon />
        <span>{t('more')}</span>
      </Button>
      <Drawer.Backdrop>
        <Drawer.Content placement="bottom">
          <Drawer.Dialog>
            <Drawer.Header>
              <Drawer.Heading>{t('moreTitle')}</Drawer.Heading>
            </Drawer.Header>
            <Drawer.Body>
              <ul className="flex flex-col">
                {items.map((item) => (
                  <li key={item.key}>
                    <Link
                      href={item.href}
                      aria-current={isCurrent(item, pathname) ? 'page' : undefined}
                      onClick={() => state.close()}
                      className="flex min-h-11 items-center gap-3 rounded-lg px-2 py-2 aria-[current=page]:font-semibold"
                    >
                      <item.icon />
                      {item.label}
                    </Link>
                  </li>
                ))}
              </ul>
            </Drawer.Body>
          </Drawer.Dialog>
        </Drawer.Content>
      </Drawer.Backdrop>
    </Drawer>
  );
}

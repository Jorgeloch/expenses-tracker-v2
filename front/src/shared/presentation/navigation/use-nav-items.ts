'use client';

import { useTranslations } from 'next-intl';
import { NAV_CONFIG, type NavItem } from './nav-items';

export function useNavItems(): NavItem[] {
  const t = useTranslations('shell.nav');
  return NAV_CONFIG.map((item) => ({ ...item, label: t(item.key) }));
}

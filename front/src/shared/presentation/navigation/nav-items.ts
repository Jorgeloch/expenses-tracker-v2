import { CardIcon, HomeIcon, type IconComponent } from '../components/icons';

export interface NavItem {
  key: string;
  href: string;
  label: string;
  icon: IconComponent;
}

/** One config feeds the bottom bar, the "Mais" sheet and the sidebar (ADR 0030). */
export const NAV_CONFIG = [
  { key: 'home', href: '/', icon: HomeIcon },
  { key: 'accounts', href: '/accounts', icon: CardIcon },
] as const;

export function isCurrent(item: Pick<NavItem, 'href'>, pathname: string): boolean {
  if (item.href === '/') return pathname === '/';
  return pathname === item.href || pathname.startsWith(`${item.href}/`);
}

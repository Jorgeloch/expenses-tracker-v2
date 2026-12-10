'use client';

import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { ChevronLeftIcon } from './icons';

/**
 * One link to the parent screen, shown above the page's h1. The visible text is the short name
 * ("Contas"); the accessible name adds "Voltar para" and contains the visible text (WCAG 2.5.3).
 * `ariaTarget` lets the spoken name differ from the visible one ("a conta" / "Conta").
 */
export function BackLink({
  href,
  label,
  ariaTarget,
}: {
  href: string;
  label: string;
  ariaTarget?: string;
}) {
  const t = useTranslations('common');
  return (
    <Link
      href={href}
      aria-label={t('backTo', { target: ariaTarget ?? label })}
      className="-ms-2 inline-flex min-h-11 min-w-11 items-center gap-1 rounded-lg px-2 text-sm font-medium text-muted hover:text-foreground hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus"
    >
      <ChevronLeftIcon width={20} height={20} />
      <span>{label}</span>
    </Link>
  );
}

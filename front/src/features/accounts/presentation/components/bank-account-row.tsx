'use client';

import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { ChevronRightIcon } from '@/shared/presentation/components/icons';
import type { BankAccountRowData } from '../view-models/use-bank-accounts-list.view-model';

/** One account: the whole row is the link to its page (at least 56px tall). */
export function BankAccountRow({ item }: { item: BankAccountRowData }) {
  const t = useTranslations('accounts.list');
  const summary = item.bankName
    ? t('rowSummaryWithBank', {
        bank: item.bankName,
        closing: item.closingDay,
        due: item.dueDay,
      })
    : t('rowSummary', { closing: item.closingDay, due: item.dueDay });
  return (
    <li>
      <Link
        href={item.href}
        className="flex min-h-14 items-center gap-3 rounded-xl border border-border bg-surface px-4 py-3 hover:bg-default focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus"
      >
        <span className="min-w-0 flex-1">
          <span className="block truncate font-medium">{item.name}</span>
          <span className="block text-sm text-muted">{summary}</span>
        </span>
        <ChevronRightIcon className="shrink-0 text-muted" />
      </Link>
    </li>
  );
}

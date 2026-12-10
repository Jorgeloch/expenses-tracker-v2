'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useEffect, useState } from 'react';
import { formatDate, formatDateLong } from '@/shared/domain/calendar-date';
import type { BillExample } from '../view-models/bank-account-form-support';

/**
 * "A purchase made today goes to the bill that closes on … and is due on …" (ADR 0036).
 * The visible sentence uses short dates; screen readers get the same sentence with long dates.
 * The container is always in the DOM so `live` makes it a polite live region.
 */
/** A day has up to two digits: wait for typing to settle before speaking the sentence. */
const SPEAK_DELAY_MS = 600;

export function BillExampleText({
  example,
  live = false,
  className,
}: {
  example: BillExample | null;
  live?: boolean;
  className?: string;
}) {
  const t = useTranslations('accounts.form');
  const locale = useLocale();
  const sentence = (format: typeof formatDate) =>
    example
      ? t('example', {
          today: format(example.today, locale),
          closesOn: format(example.closesOn, locale),
          dueOn: format(example.dueOn, locale),
        })
      : '';
  const spokenNow = sentence(formatDateLong);
  const [spokenLater, setSpokenLater] = useState(spokenNow);
  useEffect(() => {
    // Empty clears at once; a new sentence is spoken only after typing settles. The visible text
    // above is never delayed.
    const id = window.setTimeout(
      () => setSpokenLater(spokenNow),
      spokenNow === '' ? 0 : SPEAK_DELAY_MS,
    );
    return () => window.clearTimeout(id);
  }, [spokenNow]);
  const spoken = live ? spokenLater : spokenNow;
  return (
    <div className={className}>
      <p aria-hidden="true">{sentence(formatDate)}</p>
      <p
        className="sr-only"
        data-example
        {...(live ? { role: 'status', 'aria-live': 'polite', 'aria-atomic': true } : {})}
      >
        {spoken}
      </p>
    </div>
  );
}

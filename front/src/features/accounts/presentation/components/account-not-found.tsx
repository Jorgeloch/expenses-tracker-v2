'use client';

import { useTranslations } from 'next-intl';
import { LinkButton } from '@/shared/presentation/components/link-button';

/**
 * The body of a missing account. The page header (title and back link) is rendered by the view
 * itself, in the same place as in its loading state, so the back link never remounts.
 */
export function AccountNotFoundBody() {
  const t = useTranslations('accounts.detail');
  return (
    <>
      <p className="mb-4">{t('notFoundDescription')}</p>
      <LinkButton href="/accounts" variant="secondary" className="max-sm:w-full">
        {t('backToList')}
      </LinkButton>
    </>
  );
}

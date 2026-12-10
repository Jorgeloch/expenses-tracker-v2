'use client';

import { useTranslations } from 'next-intl';
import { ErrorState } from '@/shared/presentation/components/error-state';

export default function ErrorPage({ reset }: { error: Error; reset: () => void }) {
  const t = useTranslations('errors');
  return (
    <main id="main" className="mx-auto flex min-h-dvh max-w-md flex-col justify-center px-4">
      <h1 className="sr-only">{t('title')}</h1>
      <ErrorState title={t('title')} message={t('unexpected')} onRetry={reset} />
    </main>
  );
}

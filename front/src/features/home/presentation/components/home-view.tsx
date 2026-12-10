'use client';

import { useTranslations } from 'next-intl';
import { useCurrentUserViewModel } from '@/features/auth/presentation/view-models/use-current-user.view-model';
import { errorMessageKey } from '@/shared/presentation/errors/error-message-key';
import { ErrorState } from '@/shared/presentation/components/error-state';
import { LoadingState } from '@/shared/presentation/components/loading-state';
import { PageHeader } from '@/shared/presentation/components/page-header';

const firstName = (name: string) => name.trim().split(/\s+/)[0] ?? name;

/** Placeholder until the projection dashboard (F5): no fake data. */
export function HomeView() {
  const t = useTranslations();
  const { user, isLoading, error, refetch } = useCurrentUserViewModel();
  if (isLoading) return <LoadingState label={t('home.loadingUser')} />;
  if (error || !user) {
    return (
      <ErrorState
        title={t('errors.title')}
        message={t(errorMessageKey(error) as never)}
        onRetry={() => void refetch()}
      />
    );
  }
  return (
    <>
      <PageHeader title={t('home.greeting', { name: firstName(user.name) })} />
      <p>{t('home.placeholder')}</p>
    </>
  );
}

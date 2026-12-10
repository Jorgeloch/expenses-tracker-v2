'use client';

import { useTranslations } from 'next-intl';
import { ErrorState } from '@/shared/presentation/components/error-state';
import { EmptyState } from '@/shared/presentation/components/empty-state';
import { LinkButton } from '@/shared/presentation/components/link-button';
import { LoadingState } from '@/shared/presentation/components/loading-state';
import { PageHeader } from '@/shared/presentation/components/page-header';
import { Pagination } from '@/shared/presentation/components/pagination';
import { useBankAccountsListViewModel } from '../view-models/use-bank-accounts-list.view-model';
import { BankAccountRow } from './bank-account-row';

export function BankAccountsListView() {
  const t = useTranslations();
  const vm = useBankAccountsListViewModel();
  const create = (
    <LinkButton href="/accounts/new" className="max-sm:w-full">
      {t('accounts.list.new')}
    </LinkButton>
  );
  return (
    <div className="mx-auto w-full max-w-3xl">
      <PageHeader title={t('accounts.title')} actions={vm.state === 'empty' ? null : create} />
      {vm.state === 'loading' ? <LoadingState label={t('accounts.list.loading')} /> : null}
      {vm.state === 'error' ? (
        <ErrorState
          title={t('errors.title')}
          message={t(vm.errorKey as never)}
          onRetry={vm.retry}
        />
      ) : null}
      {vm.state === 'empty' ? (
        <>
          <EmptyState
            title={t('accounts.list.emptyTitle')}
            description={t('accounts.list.emptyDescription')}
          />
          <div className="flex justify-center">{create}</div>
        </>
      ) : null}
      {vm.state === 'ready' ? (
        <>
          <ul className="flex flex-col gap-2">
            {vm.items.map((item) => (
              <BankAccountRow key={item.id} item={item} />
            ))}
          </ul>
          <Pagination page={vm.page} totalPages={vm.totalPages} onPageChange={vm.goToPage} />
        </>
      ) : null}
    </div>
  );
}

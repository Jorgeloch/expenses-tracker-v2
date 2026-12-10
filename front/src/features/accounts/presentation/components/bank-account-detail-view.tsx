'use client';

import { Button } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { ConfirmDialog } from '@/shared/presentation/components/confirm-dialog';
import { ErrorState } from '@/shared/presentation/components/error-state';
import { LinkButton } from '@/shared/presentation/components/link-button';
import { LoadingState } from '@/shared/presentation/components/loading-state';
import { PageHeader } from '@/shared/presentation/components/page-header';
import { useKeyTranslator } from '@/shared/presentation/errors/use-key-translator';
import { useBankAccountDetailViewModel } from '../view-models/use-bank-account-detail.view-model';
import { AccountNotFoundBody } from './account-not-found';
import { BillExampleText } from './bill-example-text';
import { CardsSection } from './cards-section';

export function BankAccountDetailView({ id }: { id: string }) {
  const t = useTranslations('accounts.detail');
  const tb = useTranslations('accounts.back');
  const tk = useKeyTranslator();
  const vm = useBankAccountDetailViewModel(id);

  const back = { href: vm.backHref, label: tb('list') };

  if (vm.state === 'notFound' || vm.state !== 'ready' || !vm.account) {
    return (
      <div className="mx-auto w-full max-w-5xl">
        <PageHeader
          title={vm.state === 'notFound' ? t('notFoundTitle') : t('fallbackTitle')}
          back={back}
        />
        {vm.state === 'notFound' ? (
          <AccountNotFoundBody />
        ) : vm.state === 'error' ? (
          <ErrorState title={tk('errors.title')} message={tk(vm.errorKey)} onRetry={vm.retry} />
        ) : (
          <LoadingState label={t('loading')} />
        )}
      </div>
    );
  }
  const { account } = vm;
  return (
    <div className="mx-auto w-full max-w-5xl">
      <PageHeader title={vm.name} back={back} />
      <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <section
          aria-labelledby="account-info-heading"
          className="flex flex-col gap-4 rounded-xl border border-border bg-surface p-4 sm:p-6"
        >
          <h2 id="account-info-heading" className="text-xl font-semibold">
            {t('infoTitle')}
          </h2>
          <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2">
            <dt className="text-muted">{t('bank')}</dt>
            <dd className="font-medium">{vm.bankName}</dd>
            <dt className="text-muted">{t('closing')}</dt>
            <dd className="font-medium">{t('day', { day: account.closingDay })}</dd>
            <dt className="text-muted">{t('due')}</dt>
            <dd className="font-medium">{t('day', { day: account.dueDay })}</dd>
          </dl>
          <BillExampleText example={vm.example} className="text-sm text-muted" />
          <div className="flex flex-col gap-3 sm:flex-row">
            <LinkButton href={vm.editHref} variant="secondary" className="max-sm:w-full">
              {t('edit')}
            </LinkButton>
            <Button
              variant="danger-soft"
              className="min-h-11 max-sm:w-full"
              onPress={() => vm.deleteDialog.onOpenChange(true)}
            >
              {t('delete')}
            </Button>
          </div>
        </section>
        <CardsSection accountId={id} accountName={vm.name} />
      </div>
      <ConfirmDialog
        isOpen={vm.deleteDialog.isOpen}
        onOpenChange={vm.deleteDialog.onOpenChange}
        title={t('deleteTitle')}
        description={t('deleteDescription', { name: vm.name })}
        confirmLabel={t('delete')}
        onConfirm={() => void vm.deleteDialog.confirm()}
        isPending={vm.deleteDialog.isPending}
        errorMessage={vm.deleteDialog.errorKey ? tk(vm.deleteDialog.errorKey) : undefined}
      />
    </div>
  );
}

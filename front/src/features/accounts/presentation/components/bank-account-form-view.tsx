'use client';

import { Button } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { ErrorState } from '@/shared/presentation/components/error-state';
import { LinkButton } from '@/shared/presentation/components/link-button';
import { LoadingState } from '@/shared/presentation/components/loading-state';
import { PageHeader } from '@/shared/presentation/components/page-header';
import { useKeyTranslator } from '@/shared/presentation/errors/use-key-translator';
import { FormErrorSummary } from '@/shared/presentation/forms/form-error-summary';
import { FormTextField, fieldId } from '@/shared/presentation/forms/form-text-field';
import {
  useBankAccountFormViewModel,
  type BankAccountFormMode,
} from '../view-models/use-bank-account-form.view-model';
import { AccountNotFoundBody } from './account-not-found';
import { BankSelectField } from './bank-select-field';
import { BillExampleText } from './bill-example-text';

export function BankAccountFormView(props: BankAccountFormMode) {
  const t = useTranslations();
  const tk = useKeyTranslator();
  const vm = useBankAccountFormViewModel(props);
  const title = t(
    props.mode === 'create' ? 'accounts.form.createTitle' : 'accounts.form.editTitle',
  );

  const notFound = vm.state === 'notFound';
  const back =
    props.mode === 'edit' && !notFound
      ? {
          href: vm.backHref,
          label: t('accounts.back.account'),
          ariaTarget: t('accounts.back.accountTarget'),
        }
      : { href: notFound ? vm.listHref : vm.backHref, label: t('accounts.back.list') };

  if (vm.state !== 'ready') {
    return (
      <div className="mx-auto w-full max-w-xl">
        <PageHeader title={notFound ? t('accounts.detail.notFoundTitle') : title} back={back} />
        {notFound ? <AccountNotFoundBody /> : null}
        {vm.state === 'loading' ? <LoadingState label={t('accounts.form.loading')} /> : null}
        {vm.state === 'error' ? (
          <ErrorState
            title={t('errors.title')}
            message={t(vm.errorKey as never)}
            onRetry={vm.retry}
          />
        ) : null}
      </div>
    );
  }

  // react-hook-form's form object holds refs, which the React Compiler rule flags in the JSX below
  // (known false positive; see the auth views). Disabled for the returned JSX only.
  /* eslint-disable react-hooks/refs */
  return (
    <div className="mx-auto w-full max-w-xl">
      <PageHeader title={title} back={back} />
      <form
        noValidate
        onSubmit={vm.onSubmit}
        aria-busy={vm.isSubmitting}
        className="flex flex-col gap-4"
      >
        {vm.showSummary ? (
          <FormErrorSummary
            ref={vm.summaryRef}
            title={t('accounts.form.errorSummaryTitle')}
            rootMessage={vm.rootError ? tk(vm.rootError.key, vm.rootError.values) : undefined}
            items={vm.fieldErrors.map((e) => ({
              fieldId: fieldId(e.name),
              message: tk(e.messageKey),
            }))}
          />
        ) : null}
        {props.mode === 'create' ? (
          <BankSelectField control={vm.form.control} banks={vm.banks} />
        ) : (
          <div>
            <p className="text-sm text-muted">{t('accounts.form.bank')}</p>
            <p className="min-h-11 py-2 font-medium">{vm.bankName}</p>
          </div>
        )}
        <FormTextField
          control={vm.form.control}
          name="nickname"
          label={t('accounts.form.nickname')}
          autoComplete="off"
        />
        <div className="grid grid-cols-2 items-start gap-3">
          <FormTextField
            control={vm.form.control}
            name="closingDay"
            label={t('accounts.form.closingDay')}
            inputMode="numeric"
            pattern="[0-9]*"
            autoComplete="off"
            description={`${t('accounts.form.closingHelp')} ${t('accounts.form.shortMonthHelp')}`}
          />
          <FormTextField
            control={vm.form.control}
            name="dueDay"
            label={t('accounts.form.dueDay')}
            inputMode="numeric"
            pattern="[0-9]*"
            autoComplete="off"
            description={t('accounts.form.dueHelp')}
          />
        </div>
        <BillExampleText
          live
          example={vm.example}
          className={vm.example ? 'rounded-xl bg-accent-soft p-3 text-sm' : undefined}
        />
        {props.mode === 'edit' ? (
          <p className="text-sm text-muted">{t('accounts.form.editHint')}</p>
        ) : null}
        <div className="flex flex-col gap-3 sm:flex-row-reverse sm:justify-start">
          <Button
            type="submit"
            isPending={vm.isSubmitting}
            isDisabled={vm.isLocked}
            className="min-h-11 max-sm:w-full"
          >
            {vm.isSubmitting ? t('accounts.form.submitting') : t('accounts.form.submit')}
          </Button>
          <LinkButton href={vm.backHref} variant="tertiary" className="max-sm:w-full">
            {t('common.cancel')}
          </LinkButton>
        </div>
      </form>
    </div>
  );
  /* eslint-enable react-hooks/refs */
}

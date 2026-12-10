'use client';

import { Alert, Button } from '@heroui/react';
import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { useEffect } from 'react';
import { useKeyTranslator } from '@/shared/presentation/errors/use-key-translator';
import { FormErrorSummary } from '@/shared/presentation/forms/form-error-summary';
import { FormTextField, fieldId } from '@/shared/presentation/forms/form-text-field';
import { useLiveRegionStore } from '@/shared/presentation/components/live-region.store';
import { useLoginViewModel } from '../view-models/use-login.view-model';
import { AuthCard } from './auth-card';
import { PasswordField } from './password-field';

export function LoginView() {
  const t = useTranslations();
  const tk = useKeyTranslator();
  const vm = useLoginViewModel();
  const announce = useLiveRegionStore((s) => s.announce);
  useEffect(() => {
    if (vm.isSubmitting) announce(t('auth.login.submitting'));
  }, [vm.isSubmitting, announce, t]);

  // react-hook-form's form object holds refs, which the React Compiler rule flags in the JSX below
  // (known false positive). Disabled for the returned JSX only.
  /* eslint-disable react-hooks/refs */
  return (
    <AuthCard title={t('auth.login.title')} description={t('auth.login.description')}>
      {vm.expired ? (
        <Alert status="warning" role="status" className="mb-4">
          <Alert.Content>
            <Alert.Description>{t('auth.login.expired')}</Alert.Description>
          </Alert.Content>
        </Alert>
      ) : null}
      <form
        noValidate
        onSubmit={vm.onSubmit}
        aria-busy={vm.isSubmitting}
        className="flex flex-col gap-4"
      >
        {vm.showSummary ? (
          <FormErrorSummary
            ref={vm.summaryRef}
            title={t('auth.errorSummaryTitle')}
            rootMessage={vm.rootError ? tk(vm.rootError.key, vm.rootError.values) : undefined}
            items={vm.fieldErrors.map((e) => ({
              fieldId: fieldId(e.name),
              message: tk(e.messageKey),
            }))}
          />
        ) : null}
        <FormTextField
          control={vm.form.control}
          name="email"
          label={t('auth.login.email')}
          type="email"
          autoComplete="email"
        />
        <PasswordField
          control={vm.form.control}
          name="password"
          label={t('auth.login.password')}
          autoComplete="current-password"
        />
        <Button type="submit" fullWidth isDisabled={vm.isLocked} className="min-h-11">
          {vm.isSubmitting ? t('auth.login.submitting') : t('auth.login.submit')}
        </Button>
      </form>
      <p className="mt-6 text-center">
        {t('auth.login.noAccount')}{' '}
        <Link href="/register" className="inline-flex min-h-11 items-center font-medium underline">
          {t('auth.login.createAccount')}
        </Link>
      </p>
    </AuthCard>
  );
  /* eslint-enable react-hooks/refs */
}

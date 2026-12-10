import type { Metadata } from 'next';
import { getTranslations } from 'next-intl/server';
import { BankAccountFormView } from '@/features/accounts/presentation/components/bank-account-form-view';

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations('accounts.form');
  return { title: t('createTitle') };
}

export default function NewAccountPage() {
  return <BankAccountFormView mode="create" />;
}

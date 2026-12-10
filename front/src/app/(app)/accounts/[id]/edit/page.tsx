import type { Metadata } from 'next';
import { getTranslations } from 'next-intl/server';
import { BankAccountFormView } from '@/features/accounts/presentation/components/bank-account-form-view';

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations('accounts.form');
  return { title: t('editTitle') };
}

export default async function EditAccountPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <BankAccountFormView mode="edit" id={id} />;
}

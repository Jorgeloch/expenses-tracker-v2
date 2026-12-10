import type { Metadata } from 'next';
import { getTranslations } from 'next-intl/server';
import { BankAccountDetailView } from '@/features/accounts/presentation/components/bank-account-detail-view';

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations('accounts.detail');
  return { title: t('fallbackTitle') };
}

export default async function AccountPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <BankAccountDetailView id={id} />;
}

import type { Metadata } from 'next';
import { getTranslations } from 'next-intl/server';
import { BankAccountsListView } from '@/features/accounts/presentation/components/bank-accounts-list-view';

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations('accounts');
  return { title: t('metaTitle') };
}

export default function AccountsPage() {
  return <BankAccountsListView />;
}

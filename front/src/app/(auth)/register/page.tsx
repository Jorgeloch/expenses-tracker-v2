import type { Metadata } from 'next';
import { getTranslations } from 'next-intl/server';
import { RegisterView } from '@/features/auth/presentation/components/register-view';

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations('auth.register');
  return { title: t('title') };
}

export default function RegisterPage() {
  return <RegisterView />;
}

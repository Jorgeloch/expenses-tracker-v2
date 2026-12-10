import Link from 'next/link';
import { getTranslations } from 'next-intl/server';

export default async function NotFound() {
  const t = await getTranslations();
  return (
    <main id="main" className="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-4 px-4">
      <h1 className="text-2xl font-bold">{t('notFound.title')}</h1>
      <p>{t('notFound.description')}</p>
      <Link href="/" className="inline-flex min-h-11 items-center font-medium underline">
        {t('common.goHome')}
      </Link>
    </main>
  );
}

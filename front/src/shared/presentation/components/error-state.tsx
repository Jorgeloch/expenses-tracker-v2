'use client';

import { Button } from '@heroui/react';
import { useTranslations } from 'next-intl';

export function ErrorState({
  title,
  message,
  onRetry,
}: {
  title: string;
  message: string;
  onRetry?: () => void;
}) {
  const t = useTranslations('common');
  return (
    <div role="alert" className="flex flex-col gap-3 rounded-xl border border-danger p-4">
      <p className="font-semibold">{title}</p>
      <p>{message}</p>
      {onRetry ? (
        <Button onPress={onRetry} className="min-h-11 self-start">
          {t('retry')}
        </Button>
      ) : null}
    </div>
  );
}

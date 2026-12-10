'use client';

import { Button } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { PencilIcon, TrashIcon } from '@/shared/presentation/components/icons';
import type { Card } from '../../domain/entities/card.entity';

export function CardRow({
  card,
  onEdit,
  onDelete,
}: {
  card: Card;
  onEdit: (card: Card) => void;
  onDelete: (card: Card) => void;
}) {
  const t = useTranslations('accounts.cards');
  return (
    <li className="flex items-center gap-2 rounded-xl border border-border bg-background px-4 py-2">
      <div className="min-w-0 flex-1">
        <p className="font-medium">{t('last', { digits: card.lastDigits })}</p>
        {card.nickname ? <p className="truncate text-sm text-muted">{card.nickname}</p> : null}
      </div>
      <Button
        variant="secondary"
        aria-label={t('edit', { digits: card.lastDigits })}
        onPress={() => onEdit(card)}
        className="min-h-11 min-w-11"
      >
        <PencilIcon />
        <span className="hidden sm:inline">{t('editShort')}</span>
      </Button>
      <Button
        variant="danger-soft"
        aria-label={t('delete', { digits: card.lastDigits })}
        onPress={() => onDelete(card)}
        className="min-h-11 min-w-11"
      >
        <TrashIcon />
        <span className="hidden sm:inline">{t('deleteShort')}</span>
      </Button>
    </li>
  );
}

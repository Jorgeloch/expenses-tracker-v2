'use client';

import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { useContainer } from '@/shared/di/container-context';
import { useLiveRegionStore } from '@/shared/presentation/components/live-region.store';
import { errorMessageKey } from '@/shared/presentation/errors/error-message-key';
import { usePageParam } from '@/shared/presentation/hooks/use-page-param';
import type { Card } from '../../domain/entities/card.entity';
import { queryKeys } from '../query-keys';

export type CardDialog = { mode: 'create' } | { mode: 'edit'; card: Card };

const PAGE_PARAM = 'cardsPage';

export function useCardsViewModel(accountId: string) {
  const { listCards, deleteCard } = useContainer();
  const queryClient = useQueryClient();
  const t = useTranslations();
  const announce = useLiveRegionStore((s) => s.announce);

  const [knownTotal, setKnownTotal] = useState<number | undefined>(undefined);
  const { page, goToPage } = usePageParam(knownTotal, PAGE_PARAM);
  const query = useQuery({
    queryKey: queryKeys.cardsPage(accountId, page),
    queryFn: () => listCards.execute(accountId, { page }),
    placeholderData: keepPreviousData,
  });
  const totalPages = query.data?.totalPages;
  if (totalPages !== undefined && totalPages !== knownTotal) setKnownTotal(totalPages);
  const items = query.data?.items ?? [];

  const [cardDialog, setCardDialog] = useState<CardDialog | null>(null);
  const [toDelete, setToDelete] = useState<Card | null>(null);
  const [headingFocusToken, setHeadingFocusToken] = useState(0);

  const deletion = useMutation({
    mutationFn: (card: Card) => deleteCard.execute(card.id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.cardsOf(accountId) });
      // The last card of a page is gone: show the previous page instead of an empty one.
      if (items.length === 1 && page > 1) goToPage(page - 1, { replace: true });
      announce(t('accounts.announce.cardDeleted'));
      setToDelete(null);
      setHeadingFocusToken((token) => token + 1);
    },
  });

  const state = query.isError
    ? 'error'
    : query.isPending
      ? 'loading'
      : items.length === 0
        ? 'empty'
        : 'ready';

  return {
    state,
    items,
    page,
    totalPages: totalPages ?? 1,
    goToPage,
    errorKey: errorMessageKey(query.error),
    retry: () => void query.refetch(),
    cardDialog,
    openAdd: () => setCardDialog({ mode: 'create' }),
    openEdit: (card: Card) => setCardDialog({ mode: 'edit', card }),
    closeCardDialog: () => setCardDialog(null),
    askToDelete: (card: Card) => {
      deletion.reset();
      setToDelete(card);
    },
    /** Changes every time the heading should take focus (after a card is deleted). */
    headingFocusToken,
    deleteDialog: {
      isOpen: toDelete !== null,
      card: toDelete,
      onOpenChange: (open: boolean) => {
        if (!open) setToDelete(null);
      },
      confirm: async () => {
        if (toDelete) await deletion.mutateAsync(toDelete).catch(() => undefined);
      },
      isPending: deletion.isPending,
      errorKey: deletion.error ? errorMessageKey(deletion.error) : null,
    },
  } as const;
}

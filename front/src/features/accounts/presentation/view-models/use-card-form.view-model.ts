'use client';

import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useForm } from 'react-hook-form';
import { collectFieldErrors } from '@/shared/presentation/forms/collect-field-errors';
import { useContainer } from '@/shared/di/container-context';
import { useLiveRegionStore } from '@/shared/presentation/components/live-region.store';
import { mapServerError } from '@/shared/presentation/forms/map-server-error';
import { useServerError } from '@/shared/presentation/forms/use-server-error';
import type { Card } from '../../domain/entities/card.entity';
import {
  cardSchema,
  type CardFormValues,
  type CardInput,
} from '../../domain/validation/card.schema';
import { queryKeys } from '../query-keys';

const FIELD_ORDER = ['lastDigits', 'nickname'] as const;

export function useCardFormViewModel({
  accountId,
  card,
  onDone,
}: {
  accountId: string;
  /** Present when editing. */
  card?: Card;
  onDone: () => void;
}) {
  const { createCard, updateCard } = useContainer();
  const queryClient = useQueryClient();
  const t = useTranslations();
  const announce = useLiveRegionStore((s) => s.announce);

  const form = useForm<CardFormValues, unknown, CardInput>({
    resolver: zodResolver(cardSchema),
    mode: 'onTouched',
    shouldFocusError: false,
    defaultValues: { lastDigits: card?.lastDigits ?? '', nickname: card?.nickname ?? '' },
  });
  const { errors, submitCount, isSubmitting: formSubmitting } = form.formState;
  const fieldErrors = collectFieldErrors(errors, FIELD_ORDER);
  const server = useServerError(true);
  const showSummary = (submitCount > 0 && fieldErrors.length > 0) || server.rootError !== null;

  const mutation = useMutation({
    mutationFn: (input: CardInput) =>
      card ? updateCard.execute(card.id, input) : createCard.execute(accountId, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.cardsOf(accountId) });
      announce(t(card ? 'accounts.announce.cardUpdated' : 'accounts.announce.cardAdded'));
      onDone();
    },
    onError: (error) => {
      server.apply(
        mapServerError(error, {
          setError: form.setError,
          fields: { conflict: { field: 'lastDigits', key: 'accounts.cards.duplicate' } },
        }),
      );
      server.requestFocus();
    },
  });

  const onSubmit = form.handleSubmit(
    async (input) => {
      if (mutation.isPending) return;
      server.clear();
      await mutation.mutateAsync(input).catch(() => undefined);
    },
    () => server.requestFocus(),
  );

  return {
    isEditing: card !== undefined,
    form,
    onSubmit,
    isSubmitting: formSubmitting || mutation.isPending,
    rootError: server.rootError,
    isLocked: server.isLocked,
    summaryRef: server.summaryRef,
    fieldErrors,
    showSummary,
  };
}

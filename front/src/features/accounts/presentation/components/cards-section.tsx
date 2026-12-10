'use client';

import { Button } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { useEffect, useRef } from 'react';
import { ConfirmDialog } from '@/shared/presentation/components/confirm-dialog';
import { EmptyState } from '@/shared/presentation/components/empty-state';
import { ErrorState } from '@/shared/presentation/components/error-state';
import { LoadingState } from '@/shared/presentation/components/loading-state';
import { Pagination } from '@/shared/presentation/components/pagination';
import { useKeyTranslator } from '@/shared/presentation/errors/use-key-translator';
import { useCardsViewModel } from '../view-models/use-cards.view-model';
import { CardFormDialog } from './card-form-dialog';
import { CardRow } from './card-row';

/** The cards of one account: list, add and edit in a dialog, delete after confirming. */
export function CardsSection({
  accountId,
  accountName,
}: {
  accountId: string;
  accountName?: string;
}) {
  const t = useTranslations('accounts.cards');
  const tk = useKeyTranslator();
  const vm = useCardsViewModel(accountId);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const { headingFocusToken, deleteDialog } = vm;

  // After a delete the row (and its button) is gone: focus goes to the section heading, once the
  // confirmation dialog has finished closing and restoring focus.
  useEffect(() => {
    if (headingFocusToken === 0) return;
    const id = window.setTimeout(() => headingRef.current?.focus(), 0);
    return () => window.clearTimeout(id);
  }, [headingFocusToken]);

  return (
    <section
      className="flex flex-col gap-4 rounded-xl border border-border bg-surface p-4 sm:p-6"
      aria-labelledby="cards-heading"
      aria-describedby={accountName ? 'cards-description' : undefined}
    >
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <h2
          id="cards-heading"
          ref={headingRef}
          tabIndex={-1}
          className="text-xl font-semibold focus:outline-none focus-visible:ring-2 focus-visible:ring-focus"
        >
          {t('title')}
        </h2>
        <Button variant="secondary" onPress={vm.openAdd} className="min-h-11 max-sm:w-full">
          {t('add')}
        </Button>
      </div>
      {accountName ? (
        <p id="cards-description" className="-mt-2 text-sm text-muted">
          {t('description', { name: accountName })}
        </p>
      ) : null}
      {vm.state === 'loading' ? <LoadingState label={t('loading')} /> : null}
      {vm.state === 'error' ? (
        <ErrorState title={tk('errors.title')} message={tk(vm.errorKey)} onRetry={vm.retry} />
      ) : null}
      {vm.state === 'empty' ? <EmptyState description={t('emptyDescription')} /> : null}
      {vm.state === 'ready' ? (
        <>
          <ul className="flex flex-col gap-2">
            {vm.items.map((card) => (
              <CardRow key={card.id} card={card} onEdit={vm.openEdit} onDelete={vm.askToDelete} />
            ))}
          </ul>
          <Pagination page={vm.page} totalPages={vm.totalPages} onPageChange={vm.goToPage} />
        </>
      ) : null}
      {vm.cardDialog ? (
        <CardFormDialog
          key={vm.cardDialog.mode === 'edit' ? vm.cardDialog.card.id : 'new'}
          accountId={accountId}
          {...(vm.cardDialog.mode === 'edit' ? { card: vm.cardDialog.card } : {})}
          onClose={vm.closeCardDialog}
        />
      ) : null}
      <ConfirmDialog
        isOpen={deleteDialog.isOpen}
        onOpenChange={deleteDialog.onOpenChange}
        title={t('deleteTitle')}
        description={
          deleteDialog.card ? t('deleteDescription', { digits: deleteDialog.card.lastDigits }) : ''
        }
        confirmLabel={t('deleteConfirm')}
        onConfirm={() => void deleteDialog.confirm()}
        isPending={deleteDialog.isPending}
        errorMessage={deleteDialog.errorKey ? tk(deleteDialog.errorKey) : undefined}
      />
    </section>
  );
}

'use client';

import { Button } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { FormDialog } from '@/shared/presentation/components/form-dialog';
import { useKeyTranslator } from '@/shared/presentation/errors/use-key-translator';
import { FormErrorSummary } from '@/shared/presentation/forms/form-error-summary';
import { FormTextField, fieldId } from '@/shared/presentation/forms/form-text-field';
import type { Card } from '../../domain/entities/card.entity';
import { useCardFormViewModel } from '../view-models/use-card-form.view-model';

/** Mounted only while open, so every opening starts with a fresh form. */
export function CardFormDialog({
  accountId,
  card,
  onClose,
}: {
  accountId: string;
  card?: Card;
  onClose: () => void;
}) {
  const t = useTranslations('accounts.cards');
  const tk = useKeyTranslator();
  const vm = useCardFormViewModel({ accountId, ...(card ? { card } : {}), onDone: onClose });

  // See the note in bank-account-form-view.tsx about react-hooks/refs.
  /* eslint-disable react-hooks/refs */
  return (
    <FormDialog
      isOpen
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={t(vm.isEditing ? 'editTitle' : 'addTitle')}
      onSubmit={vm.onSubmit}
      isBusy={vm.isSubmitting}
      footer={
        <>
          <Button
            type="submit"
            isPending={vm.isSubmitting}
            isDisabled={vm.isLocked}
            className="min-h-11"
          >
            {vm.isSubmitting ? t('saving') : t('save')}
          </Button>
          <Button slot="close" variant="tertiary" className="min-h-11">
            {tk('common.cancel')}
          </Button>
        </>
      }
    >
      {vm.showSummary ? (
        <FormErrorSummary
          ref={vm.summaryRef}
          title={t('errorSummaryTitle')}
          rootMessage={vm.rootError ? tk(vm.rootError.key, vm.rootError.values) : undefined}
          items={vm.fieldErrors.map((e) => ({
            fieldId: fieldId(e.name),
            message: tk(e.messageKey),
          }))}
        />
      ) : null}
      <FormTextField
        control={vm.form.control}
        name="lastDigits"
        label={t('lastDigits')}
        inputMode="numeric"
        pattern="[0-9]*"
        maxLength={4}
        autoComplete="off"
        autoFocus
      />
      <FormTextField
        control={vm.form.control}
        name="nickname"
        label={t('nickname')}
        autoComplete="off"
      />
    </FormDialog>
  );
  /* eslint-enable react-hooks/refs */
}

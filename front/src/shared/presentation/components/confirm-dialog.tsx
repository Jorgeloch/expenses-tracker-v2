'use client';

import { AlertDialog, Button } from '@heroui/react';
import { useTranslations } from 'next-intl';

export interface ConfirmDialogProps {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  description: string;
  /** Names the object: "Excluir conta", "Excluir cartão". */
  confirmLabel: string;
  onConfirm: () => void;
  isPending?: boolean;
  /** A server error, already translated; the dialog stays open (ADR 0035). */
  errorMessage?: string | undefined;
}

/** Destructive confirmation: role `alertdialog`, initial focus on "Cancelar". */
export function ConfirmDialog({
  isOpen,
  onOpenChange,
  title,
  description,
  confirmLabel,
  onConfirm,
  isPending = false,
  errorMessage,
}: ConfirmDialogProps) {
  const t = useTranslations('common');
  return (
    <AlertDialog.Backdrop
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      isDismissable={false}
      isKeyboardDismissDisabled={isPending}
    >
      <AlertDialog.Container>
        <AlertDialog.Dialog className="sm:max-w-md">
          <AlertDialog.Header>
            <AlertDialog.Icon status="danger" aria-hidden="true" />
            <AlertDialog.Heading>{title}</AlertDialog.Heading>
          </AlertDialog.Header>
          <AlertDialog.Body>
            <p>{description}</p>
            {errorMessage ? (
              <p role="alert" className="mt-3 rounded-xl border border-danger bg-danger/10 p-3">
                {errorMessage}
              </p>
            ) : null}
          </AlertDialog.Body>
          <AlertDialog.Footer className="max-sm:flex-col max-sm:[&>*]:w-full">
            <Button
              slot="close"
              variant="tertiary"
              autoFocus
              isDisabled={isPending}
              className="min-h-11"
            >
              {t('cancel')}
            </Button>
            <Button
              variant="danger-soft"
              isPending={isPending}
              isDisabled={isPending}
              onPress={onConfirm}
              className="min-h-11"
            >
              {confirmLabel}
            </Button>
          </AlertDialog.Footer>
        </AlertDialog.Dialog>
      </AlertDialog.Container>
    </AlertDialog.Backdrop>
  );
}

'use client';

import { Modal } from '@heroui/react';
import type { FormEventHandler, ReactNode } from 'react';

export interface FormDialogProps {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  onSubmit: FormEventHandler<HTMLFormElement>;
  /** The fields. */
  children: ReactNode;
  /** The buttons, primary first (DOM order is focus order); the submit button lives here. */
  footer: ReactNode;
  isBusy?: boolean;
}

/** A modal form: full screen on phones, centred from `sm`; named by its heading. */
export function FormDialog({
  isOpen,
  onOpenChange,
  title,
  onSubmit,
  children,
  footer,
  isBusy = false,
}: FormDialogProps) {
  return (
    <Modal.Backdrop isOpen={isOpen} onOpenChange={onOpenChange}>
      <Modal.Container className="max-sm:p-0">
        <Modal.Dialog className="max-sm:h-full max-sm:rounded-none sm:max-w-md">
          <Modal.CloseTrigger className="min-h-11 min-w-11" />
          <Modal.Header className="mb-3">
            <Modal.Heading>{title}</Modal.Heading>
          </Modal.Header>
          <form noValidate onSubmit={onSubmit} aria-busy={isBusy} className="flex flex-1 flex-col">
            <Modal.Body className="flex flex-col gap-4 p-1">{children}</Modal.Body>
            <Modal.Footer className="max-sm:mt-auto max-sm:flex-col sm:flex-row-reverse sm:justify-start max-sm:[&>*]:w-full">
              {footer}
            </Modal.Footer>
          </form>
        </Modal.Dialog>
      </Modal.Container>
    </Modal.Backdrop>
  );
}

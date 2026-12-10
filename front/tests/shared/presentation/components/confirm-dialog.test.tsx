import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { ConfirmDialog } from '@/shared/presentation/components/confirm-dialog';
import { renderWithProviders } from '../../../support/render';

function Harness({
  onConfirm = () => undefined,
  isPending = false,
  errorMessage,
}: {
  onConfirm?: () => void;
  isPending?: boolean;
  errorMessage?: string;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button onClick={() => setOpen(true)}>Excluir tudo</button>
      <ConfirmDialog
        isOpen={open}
        onOpenChange={setOpen}
        title="Excluir conta"
        description="Excluir Pessoal? Isso não pode ser desfeito."
        confirmLabel="Excluir conta"
        onConfirm={onConfirm}
        isPending={isPending}
        errorMessage={errorMessage}
      />
    </>
  );
}

describe('ConfirmDialog', () => {
  it('is an alertdialog with a name and a description, and focuses Cancelar', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness />);
    await user.click(screen.getByRole('button', { name: 'Excluir tudo' }));
    const dialog = await screen.findByRole('alertdialog', { name: 'Excluir conta' });
    expect(dialog).toHaveTextContent('Excluir Pessoal? Isso não pode ser desfeito.');
    await waitFor(() => expect(screen.getByRole('button', { name: 'Cancelar' })).toHaveFocus());
  });

  it('calls back on confirm and keeps the dialog open until the caller closes it', async () => {
    const onConfirm = vi.fn();
    const user = userEvent.setup();
    renderWithProviders(<Harness onConfirm={onConfirm} />);
    await user.click(screen.getByRole('button', { name: 'Excluir tudo' }));
    await user.click(await screen.findByRole('button', { name: 'Excluir conta' }));
    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(screen.getByRole('alertdialog')).toBeInTheDocument();
  });

  it('disables both buttons while pending', async () => {
    const user = userEvent.setup();
    const { rerender } = renderWithProviders(<Harness />);
    await user.click(screen.getByRole('button', { name: 'Excluir tudo' }));
    await screen.findByRole('alertdialog');
    rerender(<Harness isPending />);
    expect(screen.getByRole('button', { name: 'Cancelar' })).toBeDisabled();
    expect(screen.getByRole('button', { name: /Excluir conta/ })).toBeDisabled();
  });

  it('shows a server error with role alert inside the dialog', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness errorMessage="Esta conta tem despesas." />);
    await user.click(screen.getByRole('button', { name: 'Excluir tudo' }));
    const dialog = await screen.findByRole('alertdialog');
    const alert = screen.getByRole('alert');
    expect(dialog).toContainElement(alert);
    expect(alert).toHaveTextContent('Esta conta tem despesas.');
  });

  it('closes on Escape and on Cancelar, returning focus to the trigger', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness />);
    const trigger = screen.getByRole('button', { name: 'Excluir tudo' });
    await user.click(trigger);
    await screen.findByRole('alertdialog');
    await user.keyboard('{Escape}');
    await waitFor(() => expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument());
    await waitFor(() => expect(trigger).toHaveFocus());

    await user.click(trigger);
    await user.click(await screen.findByRole('button', { name: 'Cancelar' }));
    await waitFor(() => expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument());
    await waitFor(() => expect(trigger).toHaveFocus());
  });
});

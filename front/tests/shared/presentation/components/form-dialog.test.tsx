import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { FormDialog } from '@/shared/presentation/components/form-dialog';
import { renderWithProviders } from '../../../support/render';

function Harness({ onSubmit = () => undefined }: { onSubmit?: () => void }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button onClick={() => setOpen(true)}>Adicionar cartão</button>
      <FormDialog
        isOpen={open}
        onOpenChange={setOpen}
        title="Novo cartão"
        onSubmit={onSubmit}
        footer={<button type="submit">Salvar</button>}
      >
        <label>
          Dígitos <input name="digits" />
        </label>
      </FormDialog>
    </>
  );
}

describe('FormDialog', () => {
  it('is a dialog named by its heading, with the fields and the footer inside a form', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness />);
    await user.click(screen.getByRole('button', { name: 'Adicionar cartão' }));
    const dialog = await screen.findByRole('dialog', { name: 'Novo cartão' });
    expect(dialog).toContainElement(screen.getByLabelText('Dígitos'));
    expect(dialog).toContainElement(screen.getByRole('button', { name: 'Salvar' }));
    expect(screen.getByRole('heading', { name: 'Novo cartão' })).toBeInTheDocument();
  });

  it('submits the form', async () => {
    const onSubmit = vi.fn();
    const user = userEvent.setup();
    renderWithProviders(<Harness onSubmit={onSubmit} />);
    await user.click(screen.getByRole('button', { name: 'Adicionar cartão' }));
    await user.click(await screen.findByRole('button', { name: 'Salvar' }));
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it('closes on Escape and restores focus to the opener', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness />);
    const opener = screen.getByRole('button', { name: 'Adicionar cartão' });
    await user.click(opener);
    await screen.findByRole('dialog');
    await user.keyboard('{Escape}');
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expect(opener).toHaveFocus());
  });
});

import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { CardsSection } from '@/features/accounts/presentation/components/cards-section';
import { DuplicateCardDigitsError } from '@/features/accounts/domain/errors/account-errors';
import { pageOf, virtual } from '../../../../support/accounts-fakes';
import { makeContainer, renderWithProviders } from '../../../../support/render';

describe('CardsSection', () => {
  it('lists cards with buttons that carry the digits in their names', async () => {
    renderWithProviders(<CardsSection accountId="a1" />);
    expect(screen.getByRole('heading', { level: 2, name: 'Cartões' })).toBeInTheDocument();
    expect(await screen.findByText('Final 9420')).toBeInTheDocument();
    expect(screen.getByText('Virtual')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Editar cartão final 9420' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Excluir cartão final 9420' })).toBeInTheDocument();
    for (const name of ['Editar cartão final 9420', 'Excluir cartão final 9420']) {
      expect(screen.getByRole('button', { name }).className).toContain('min-h-11');
    }
  });

  it('explains that cards are optional when there are none', async () => {
    renderWithProviders(<CardsSection accountId="a1" />, {
      container: makeContainer({ listCards: { execute: vi.fn(async () => pageOf([])) } }),
    });
    expect(await screen.findByText(/Nenhum cartão cadastrado/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Adicionar cartão' })).toBeInTheDocument();
  });

  it('adds a card in a dialog: validates, saves, closes and returns focus to the opener', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<CardsSection accountId="a1" />);
    const opener = await screen.findByRole('button', { name: 'Adicionar cartão' });
    await user.click(opener);
    const dialog = await screen.findByRole('dialog', { name: 'Adicionar cartão' });
    await user.click(within(dialog).getByRole('button', { name: 'Salvar' }));
    expect(await within(dialog).findByRole('alert')).toHaveTextContent('Preencha este campo.');
    expect(container.createCard.execute).not.toHaveBeenCalled();

    await user.type(within(dialog).getByRole('textbox', { name: 'Últimos 4 dígitos' }), '1111');
    await user.click(within(dialog).getByRole('button', { name: 'Salvar' }));
    await waitFor(() =>
      expect(container.createCard.execute).toHaveBeenCalledWith('a1', {
        lastDigits: '1111',
        nickname: '',
      }),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await waitFor(() => expect(opener).toHaveFocus());
  });

  it('the digits field is numeric, 4 long, and a duplicate shows on the field', async () => {
    const user = userEvent.setup();
    renderWithProviders(<CardsSection accountId="a1" />, {
      container: makeContainer({
        createCard: { execute: vi.fn().mockRejectedValue(new DuplicateCardDigitsError()) },
      }),
    });
    await user.click(await screen.findByRole('button', { name: 'Adicionar cartão' }));
    const dialog = await screen.findByRole('dialog');
    const digits = within(dialog).getByRole('textbox', { name: 'Últimos 4 dígitos' });
    expect(digits).toHaveAttribute('inputmode', 'numeric');
    expect(digits).toHaveAttribute('maxlength', '4');
    expect(digits).toHaveAttribute('autocomplete', 'off');
    await user.type(digits, '9420');
    await user.click(within(dialog).getByRole('button', { name: 'Salvar' }));
    await waitFor(() => expect(digits).toBeInvalid());
    expect(digits).toHaveAccessibleDescription(/Esta conta já tem um cartão com esses 4 dígitos\./);
    expect(screen.getByRole('dialog')).toBeInTheDocument();
  });

  it('edits a card prefilled from the list, and Cancelar closes the dialog', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<CardsSection accountId="a1" />);
    await user.click(await screen.findByRole('button', { name: 'Editar cartão final 9420' }));
    const dialog = await screen.findByRole('dialog', { name: 'Editar cartão' });
    expect(within(dialog).getByRole('textbox', { name: 'Últimos 4 dígitos' })).toHaveValue('9420');
    const nickname = within(dialog).getByRole('textbox', { name: 'Apelido (opcional)' });
    expect(nickname).toHaveValue('Virtual');
    await user.clear(nickname);
    await user.type(nickname, 'Físico');
    await user.click(within(dialog).getByRole('button', { name: 'Salvar' }));
    await waitFor(() =>
      expect(container.updateCard.execute).toHaveBeenCalledWith(virtual.id, {
        lastDigits: '9420',
        nickname: 'Físico',
      }),
    );

    await user.click(screen.getByRole('button', { name: 'Editar cartão final 9420' }));
    const again = await screen.findByRole('dialog');
    await user.click(within(again).getByRole('button', { name: 'Cancelar' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('deletes after confirming, then focuses the Cartões heading', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<CardsSection accountId="a1" />);
    await user.click(await screen.findByRole('button', { name: 'Excluir cartão final 9420' }));
    const dialog = await screen.findByRole('alertdialog', { name: 'Excluir cartão' });
    expect(dialog).toHaveTextContent('Excluir o cartão final 9420?');
    await waitFor(() =>
      expect(within(dialog).getByRole('button', { name: 'Cancelar' })).toHaveFocus(),
    );
    await user.click(within(dialog).getByRole('button', { name: 'Excluir cartão' }));
    await waitFor(() => expect(container.deleteCard.execute).toHaveBeenCalledWith('c1'));
    await waitFor(() => expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument());
    const heading = screen.getByRole('heading', { level: 2, name: 'Cartões' });
    await waitFor(() => expect(heading).toHaveFocus());
    expect(heading).toHaveAttribute('tabindex', '-1');
  });

  it('describes the region with the account name when given', async () => {
    renderWithProviders(<CardsSection accountId="a1" accountName="Pessoal" />);
    const region = await screen.findByRole('region', { name: 'Cartões' });
    expect(region).toHaveAccessibleDescription('Cartões da conta Pessoal');
  });
});

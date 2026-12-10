import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { BankAccountDetailView } from '@/features/accounts/presentation/components/bank-account-detail-view';
import { AccountInUseError } from '@/features/accounts/domain/errors/account-errors';
import { NotFoundError } from '@/shared/domain/app-error';
import { useReturnToStore } from '@/shared/presentation/navigation/return-to.store';
import { NetworkError } from '@/shared/domain/app-error';
import { makeContainer, renderWithProviders } from '../../../../support/render';

describe('BankAccountDetailView', () => {
  it('has the account name as h1, a summary list, and Editar and Excluir actions', async () => {
    renderWithProviders(<BankAccountDetailView id="a1" />);
    expect(await screen.findByRole('heading', { level: 1, name: 'Pessoal' })).toBeInTheDocument();
    const terms = screen.getAllByRole('term').map((el) => el.textContent);
    expect(terms).toEqual(expect.arrayContaining(['Banco', 'Fechamento', 'Vencimento']));
    const summary = document.querySelector('dl')!;
    expect(within(summary as HTMLElement).getByText('Nubank')).toBeInTheDocument();
    expect(within(summary as HTMLElement).getByText('Dia 1')).toBeInTheDocument();
    expect(within(summary as HTMLElement).getByText('Dia 9')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Editar conta' })).toHaveAttribute(
      'href',
      '/accounts/a1/edit',
    );
    expect(screen.getByRole('button', { name: 'Excluir conta' })).toBeInTheDocument();
  });

  it('Excluir conta opens the confirmation with focus on Cancelar and the account name', async () => {
    const user = userEvent.setup();
    renderWithProviders(<BankAccountDetailView id="a1" />);
    await user.click(await screen.findByRole('button', { name: 'Excluir conta' }));
    const dialog = await screen.findByRole('alertdialog', { name: 'Excluir conta' });
    expect(dialog).toHaveTextContent('Excluir Pessoal? Os cartões desta conta');
    await waitFor(() => expect(screen.getByRole('button', { name: 'Cancelar' })).toHaveFocus());
  });

  it('confirming deletes through the use case', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<BankAccountDetailView id="a1" />);
    await user.click(await screen.findByRole('button', { name: 'Excluir conta' }));
    const dialog = await screen.findByRole('alertdialog');
    await user.click(within(dialog).getByRole('button', { name: 'Excluir conta' }));
    await waitFor(() => expect(container.deleteBankAccount.execute).toHaveBeenCalledWith('a1'));
  });

  it('shows the 409 message inside the dialog, which stays open', async () => {
    const user = userEvent.setup();
    renderWithProviders(<BankAccountDetailView id="a1" />, {
      container: makeContainer({
        deleteBankAccount: { execute: vi.fn().mockRejectedValue(new AccountInUseError()) },
      }),
    });
    await user.click(await screen.findByRole('button', { name: 'Excluir conta' }));
    const dialog = await screen.findByRole('alertdialog');
    await user.click(within(dialog).getByRole('button', { name: 'Excluir conta' }));
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      'Esta conta tem despesas ou despesas recorrentes.',
    );
    expect(screen.getByRole('alertdialog')).toBeInTheDocument();
  });

  it('the not-found state keeps an h1 and links back', async () => {
    renderWithProviders(<BankAccountDetailView id="zzz" />, {
      container: makeContainer({
        getBankAccount: { execute: vi.fn().mockRejectedValue(new NotFoundError()) },
      }),
    });
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Conta não encontrada' }),
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Voltar para as contas' })).toHaveAttribute(
      'href',
      '/accounts',
    );
  });

  it('shows the cards section with its own heading', async () => {
    renderWithProviders(<BankAccountDetailView id="a1" />);
    expect(await screen.findByRole('heading', { level: 2, name: 'Cartões' })).toBeInTheDocument();
    expect(await screen.findByText('Final 9420')).toBeInTheDocument();
  });

  describe('back link and regions (pass 1)', () => {
    it('the back link goes to /accounts, or to the remembered list URL', async () => {
      useReturnToStore.setState({ hrefs: {} });
      const first = renderWithProviders(<BankAccountDetailView id="a1" />);
      expect(await screen.findByRole('link', { name: 'Voltar para Contas' })).toHaveAttribute(
        'href',
        '/accounts',
      );
      first.unmount();
      useReturnToStore.getState().remember('accounts', '/accounts?page=2');
      renderWithProviders(<BankAccountDetailView id="a1" />);
      expect(await screen.findByRole('link', { name: 'Voltar para Contas' })).toHaveAttribute(
        'href',
        '/accounts?page=2',
      );
    });

    it('has the back link in the loading, error and not-found states', async () => {
      useReturnToStore.setState({ hrefs: {} });
      const loading = renderWithProviders(<BankAccountDetailView id="a1" />);
      expect(screen.getByRole('link', { name: 'Voltar para Contas' })).toBeInTheDocument();
      loading.unmount();
      renderWithProviders(<BankAccountDetailView id="a1" />, {
        container: makeContainer({
          getBankAccount: { execute: vi.fn().mockRejectedValue(new NetworkError()) },
        }),
      });
      await screen.findByRole('alert');
      expect(screen.getByRole('link', { name: 'Voltar para Contas' })).toBeInTheDocument();
    });

    it('has two named regions in order: Dados da conta, then Cartões', async () => {
      renderWithProviders(<BankAccountDetailView id="a1" />);
      const info = await screen.findByRole('region', { name: 'Dados da conta' });
      const cards = screen.getByRole('region', { name: 'Cartões' });
      expect(info.compareDocumentPosition(cards) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
      expect(
        within(info).getByRole('heading', { level: 2, name: 'Dados da conta' }),
      ).toBeInTheDocument();
      expect(within(cards).getByRole('heading', { level: 2, name: 'Cartões' })).toHaveAttribute(
        'id',
        'cards-heading',
      );
    });

    it('keeps the account actions inside "Dados da conta" and the card actions outside it', async () => {
      renderWithProviders(<BankAccountDetailView id="a1" />);
      const info = await screen.findByRole('region', { name: 'Dados da conta' });
      expect(within(info).getByRole('link', { name: 'Editar conta' })).toBeInTheDocument();
      expect(within(info).getByRole('button', { name: 'Excluir conta' })).toBeInTheDocument();
      expect(
        within(info).queryByRole('button', { name: 'Adicionar cartão' }),
      ).not.toBeInTheDocument();
      expect(info.querySelector('dl')).not.toBeNull();
    });

    it('describes the cards region with the account name', async () => {
      renderWithProviders(<BankAccountDetailView id="a1" />);
      const cards = await screen.findByRole('region', { name: 'Cartões' });
      expect(cards).toHaveAccessibleDescription('Cartões da conta Pessoal');
    });

    it('keeps the same back link element from loading to not found (no remount)', async () => {
      renderWithProviders(<BankAccountDetailView id="a1" />, {
        container: makeContainer({
          getBankAccount: { execute: vi.fn().mockRejectedValue(new NotFoundError()) },
        }),
      });
      const before = screen.getByRole('link', { name: 'Voltar para Contas' });
      await screen.findByRole('heading', { level: 1, name: 'Conta não encontrada' });
      expect(screen.getByRole('link', { name: 'Voltar para Contas' })).toBe(before);
    });
  });
});

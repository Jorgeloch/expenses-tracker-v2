import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { BankAccountsListView } from '@/features/accounts/presentation/components/bank-accounts-list-view';
import { NetworkError } from '@/shared/domain/app-error';
import { interAccount, pageOf, pessoal } from '../../../../support/accounts-fakes';
import { setSearch } from '../../../../support/navigation';
import { makeContainer, renderWithProviders } from '../../../../support/render';

describe('BankAccountsListView', () => {
  it('shows the h1, a link to create and one link per account', async () => {
    renderWithProviders(<BankAccountsListView />);
    expect(screen.getByRole('heading', { level: 1, name: 'Contas e cartões' })).toBeInTheDocument();
    expect(screen.getByRole('status', { name: 'Carregando contas…' })).toBeInTheDocument();
    const list = await screen.findByRole('list');
    expect(screen.getByRole('link', { name: 'Nova conta' })).toHaveAttribute(
      'href',
      '/accounts/new',
    );
    const rows = within(list).getAllByRole('link');
    expect(rows).toHaveLength(2);
    expect(rows[0]).toHaveAttribute('href', '/accounts/a1');
    expect(rows[0]).toHaveAccessibleName(/Pessoal/);
    expect(rows[0]).toHaveTextContent('Nubank · Fecha dia 1 · Vence dia 9');
    expect(rows[1]).toHaveAttribute('href', '/accounts/a2');
    expect(rows[1]).toHaveTextContent('Inter');
    expect(rows[1]).toHaveTextContent('Fecha dia 8 · Vence dia 15');
    expect(rows[1]).not.toHaveTextContent('Inter · Fecha');
  });

  it('the empty state explains and offers a single "Nova conta" link', async () => {
    renderWithProviders(<BankAccountsListView />, {
      container: makeContainer({ listBankAccounts: { execute: vi.fn(async () => pageOf([])) } }),
    });
    expect(await screen.findByText(/Você ainda não tem contas/)).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: 'Nova conta' })).toHaveLength(1);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('the error state shows an alert and "Tentar novamente" refetches', async () => {
    const execute = vi
      .fn()
      .mockRejectedValueOnce(new NetworkError())
      .mockResolvedValue(pageOf([pessoal]));
    const user = userEvent.setup();
    renderWithProviders(<BankAccountsListView />, {
      container: makeContainer({ listBankAccounts: { execute } }),
    });
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Sem conexão com o servidor');
    await user.click(screen.getByRole('button', { name: 'Tentar novamente' }));
    expect(await screen.findByRole('link', { name: /Pessoal/ })).toBeInTheDocument();
    expect(execute).toHaveBeenCalledTimes(2);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('paginates through the URL', async () => {
    setSearch('page=2');
    const user = userEvent.setup();
    renderWithProviders(<BankAccountsListView />, {
      container: makeContainer({
        listBankAccounts: {
          execute: vi.fn(async () => pageOf([interAccount], { page: 2, totalPages: 3 })),
        },
      }),
    });
    expect(await screen.findByText('Página 2 de 3')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Próxima página' }));
    await waitFor(() =>
      expect(
        (screen.getByRole('button', { name: 'Próxima página' }) as HTMLButtonElement).disabled,
      ).toBe(false),
    );
  });
});

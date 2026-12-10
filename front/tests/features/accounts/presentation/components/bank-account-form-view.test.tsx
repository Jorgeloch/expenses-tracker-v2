import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { BankAccountFormView } from '@/features/accounts/presentation/components/bank-account-form-view';
import { NotFoundError } from '@/shared/domain/app-error';
import { pessoal } from '../../../../support/accounts-fakes';
import { useReturnToStore } from '@/shared/presentation/navigation/return-to.store';
import { makeContainer, renderWithProviders } from '../../../../support/render';

afterEach(() => vi.useRealTimers());

describe('BankAccountFormView (create)', () => {
  it('has one h1, labelled fields, numeric day inputs, help texts and a cancel link', async () => {
    renderWithProviders(<BankAccountFormView mode="create" />);
    expect(await screen.findByRole('button', { name: /Banco/ })).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1, name: 'Nova conta' })).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Apelido (opcional)' })).toBeInTheDocument();
    const closing = screen.getByRole('textbox', { name: 'Dia de fechamento' });
    const due = screen.getByRole('textbox', { name: 'Dia de vencimento' });
    for (const input of [closing, due]) {
      expect(input).toHaveAttribute('inputmode', 'numeric');
      expect(input).toHaveAttribute('pattern', '[0-9]*');
      expect(input).toHaveAttribute('autocomplete', 'off');
    }
    expect(closing).toHaveAccessibleDescription(/Compras feitas a partir do dia de fechamento/);
    expect(closing).toHaveAccessibleDescription(/Em meses mais curtos, vale o último dia do mês/);
    expect(due).toHaveAccessibleDescription('O vencimento é o dia em que a fatura é paga.');
    expect(screen.getByRole('button', { name: 'Salvar' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Cancelar' })).toHaveAttribute('href', '/accounts');
    expect(screen.queryByText(/Mudar os dias vale/)).not.toBeInTheDocument();
  });

  it('lists every invalid field in a focused summary, linking to the fields', async () => {
    const user = userEvent.setup();
    renderWithProviders(<BankAccountFormView mode="create" />);
    await user.click(await screen.findByRole('button', { name: 'Salvar' }));
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveFocus();
    expect(alert).toHaveTextContent('Preencha este campo.');
    expect(screen.getAllByRole('link', { name: 'Preencha este campo.' })).toHaveLength(3);
    const closing = screen.getByRole('textbox', { name: 'Dia de fechamento' });
    expect(closing).toBeInvalid();
    expect(closing).toHaveAccessibleDescription(/Preencha este campo\./);
  });

  it('shows the live example once both days are valid, in a polite live region', async () => {
    vi.useFakeTimers({ toFake: ['Date'], now: new Date('2026-12-10T15:00:00Z') });
    const user = userEvent.setup({ advanceTimers: () => undefined });
    renderWithProviders(<BankAccountFormView mode="create" />);
    const closing = await screen.findByRole('textbox', { name: 'Dia de fechamento' });
    const live = document.querySelector('[aria-live="polite"][data-example]')!;
    expect(live).toBeInTheDocument();
    expect(live).toBeEmptyDOMElement();
    await user.type(closing, '25');
    await user.type(screen.getByRole('textbox', { name: 'Dia de vencimento' }), '5');
    // The screen-reader copy waits for typing to settle (real timers: only Date is faked).
    expect(live).toBeEmptyDOMElement();
    await waitFor(
      () =>
        expect(live).toHaveTextContent(
          'Uma compra feita hoje (10 de dezembro de 2026) entra na fatura que fecha em 25 de dezembro de 2026 e vence em 5 de janeiro de 2027.',
        ),
      { timeout: 2000 },
    );
    expect(
      screen.getByText(
        'Uma compra feita hoje (10/12/2026) entra na fatura que fecha em 25/12/2026 e vence em 05/01/2027.',
      ),
    ).toHaveAttribute('aria-hidden', 'true');
    await user.clear(closing);
    await user.type(closing, '99');
    expect(live).toBeEmptyDOMElement();
  });

  it('creates an account through the use case with parsed days', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<BankAccountFormView mode="create" />);
    await user.click(await screen.findByRole('button', { name: /Banco/ }));
    await user.click(await screen.findByRole('option', { name: 'Nubank' }));
    await user.type(screen.getByRole('textbox', { name: 'Dia de fechamento' }), '1');
    await user.type(screen.getByRole('textbox', { name: 'Dia de vencimento' }), '9');
    await user.click(screen.getByRole('button', { name: 'Salvar' }));
    await waitFor(() =>
      expect(container.createBankAccount.execute).toHaveBeenCalledWith({
        bankCode: 'nubank',
        nickname: '',
        closingDay: 1,
        dueDay: 9,
      }),
    );
  });
});

describe('BankAccountFormView (edit)', () => {
  it('is prefilled, shows the bank as read-only text and the edit hint', async () => {
    renderWithProviders(<BankAccountFormView mode="edit" id="a1" />);
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Editar conta' }),
    ).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: 'Apelido (opcional)' })).toHaveValue('Pessoal'),
    );
    expect(screen.getByRole('textbox', { name: 'Dia de fechamento' })).toHaveValue('1');
    expect(screen.getByRole('textbox', { name: 'Dia de vencimento' })).toHaveValue('9');
    expect(screen.queryByRole('button', { name: /Banco/ })).not.toBeInTheDocument();
    expect(screen.getByText('Banco')).toBeInTheDocument();
    expect(screen.getByText('Nubank')).toBeInTheDocument();
    expect(screen.getByText(/Mudar os dias vale para novas compras/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Cancelar' })).toHaveAttribute('href', '/accounts/a1');
  });

  it('saves every field', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<BankAccountFormView mode="edit" id="a1" />);
    const due = await screen.findByRole('textbox', { name: 'Dia de vencimento' });
    await waitFor(() => expect(due).toHaveValue('9'));
    await user.clear(due);
    await user.type(due, '10');
    await user.click(screen.getByRole('button', { name: 'Salvar' }));
    await waitFor(() =>
      expect(container.updateBankAccount.execute).toHaveBeenCalledWith('a1', {
        nickname: pessoal.nickname,
        closingDay: 1,
        dueDay: 10,
      }),
    );
  });

  it('shows the not-found state with a link back', async () => {
    renderWithProviders(<BankAccountFormView mode="edit" id="zzz" />, {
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
});

describe('BankAccountFormView back navigation (pass 1)', () => {
  it('create: the back link and Cancelar go to the remembered list URL', async () => {
    useReturnToStore.setState({ hrefs: {} });
    useReturnToStore.getState().remember('accounts', '/accounts?page=2');
    renderWithProviders(<BankAccountFormView mode="create" />);
    expect(await screen.findByRole('link', { name: 'Voltar para Contas' })).toHaveAttribute(
      'href',
      '/accounts?page=2',
    );
    expect(await screen.findByRole('link', { name: 'Cancelar' })).toHaveAttribute(
      'href',
      '/accounts?page=2',
    );
  });

  it('create: falls back to /accounts when nothing is remembered', async () => {
    useReturnToStore.setState({ hrefs: {} });
    renderWithProviders(<BankAccountFormView mode="create" />);
    expect(await screen.findByRole('link', { name: 'Cancelar' })).toHaveAttribute(
      'href',
      '/accounts',
    );
  });

  it('edit: the back link is "Voltar para a conta" to the account', async () => {
    renderWithProviders(<BankAccountFormView mode="edit" id="a1" />);
    expect(await screen.findByRole('link', { name: 'Voltar para a conta' })).toHaveAttribute(
      'href',
      '/accounts/a1',
    );
  });

  it('keeps the back link in the loading and not-found states', async () => {
    useReturnToStore.setState({ hrefs: {} });
    const loading = renderWithProviders(<BankAccountFormView mode="edit" id="a1" />);
    expect(screen.getByRole('link', { name: 'Voltar para a conta' })).toBeInTheDocument();
    loading.unmount();
    renderWithProviders(<BankAccountFormView mode="edit" id="zzz" />, {
      container: makeContainer({
        getBankAccount: { execute: vi.fn().mockRejectedValue(new NotFoundError()) },
      }),
    });
    await screen.findByRole('heading', { level: 1, name: 'Conta não encontrada' });
    expect(screen.getByRole('link', { name: 'Voltar para Contas' })).toBeInTheDocument();
  });
});

import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { LoginView } from '@/features/auth/presentation/components/login-view';
import { InvalidCredentialsError } from '@/shared/domain/app-error';
import { setSearch } from '../../../../support/navigation';
import { makeContainer, renderWithProviders } from '../../../../support/render';

describe('LoginView', () => {
  it('has one h1, labelled fields and a link to register', () => {
    renderWithProviders(<LoginView />);
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
    expect(screen.getByRole('heading', { level: 1, name: 'Entrar' })).toBeInTheDocument();
    const email = screen.getByRole('textbox', { name: 'E-mail' });
    expect(email).toHaveAttribute('type', 'email');
    expect(email).toHaveAttribute('autocomplete', 'email');
    expect(screen.getByLabelText('Senha')).toHaveAttribute('autocomplete', 'current-password');
    expect(screen.getByRole('link', { name: 'Criar conta' })).toHaveAttribute('href', '/register');
  });
  it('announces the expired banner politely', () => {
    setSearch('reason=expired');
    renderWithProviders(<LoginView />);
    expect(
      screen.getByText('Sua sessão expirou. Entre novamente para continuar.'),
    ).toBeInTheDocument();
    expect(
      screen
        .getByText('Sua sessão expirou. Entre novamente para continuar.')
        .closest('[role="status"]'),
    ).not.toBeNull();
  });
  it('without the reason there is no banner', () => {
    renderWithProviders(<LoginView />);
    expect(screen.queryByText(/sessão expirou/)).not.toBeInTheDocument();
  });
  it('on an empty submit shows a focused alert summary and per-field errors', async () => {
    const user = userEvent.setup();
    renderWithProviders(<LoginView />);
    await user.click(screen.getByRole('button', { name: 'Entrar' }));
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Corrija os campos abaixo');
    expect(alert).toHaveFocus();
    expect(screen.getByRole('textbox', { name: 'E-mail' })).toBeInvalid();
    expect(screen.getByRole('textbox', { name: 'E-mail' })).toHaveAccessibleDescription(
      /Preencha este campo\./,
    );
    await user.click(screen.getAllByRole('link', { name: 'Preencha este campo.' })[0]!);
    expect(screen.getByRole('textbox', { name: 'E-mail' })).toHaveFocus();
  });
  it('submits by keyboard only', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<LoginView />);
    await user.tab();
    expect(screen.getByRole('textbox', { name: 'E-mail' })).toHaveFocus();
    await user.keyboard('Maria@Example.test');
    await user.tab();
    expect(screen.getByLabelText('Senha')).toHaveFocus();
    await user.keyboard('secret-pass{Enter}');
    expect(container.loginUser.execute).toHaveBeenCalledWith({
      email: 'maria@example.test',
      password: 'secret-pass',
    });
  });
  it('announces wrong credentials in a focused alert', async () => {
    const user = userEvent.setup();
    renderWithProviders(<LoginView />, {
      container: makeContainer({
        loginUser: { execute: vi.fn().mockRejectedValue(new InvalidCredentialsError()) },
      }),
    });
    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'a@b.co');
    await user.type(screen.getByLabelText('Senha'), 'wrong-pass');
    await user.click(screen.getByRole('button', { name: 'Entrar' }));
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('E-mail ou senha incorretos.');
    expect(alert).toHaveFocus();
  });
  it('marks the submit as busy while submitting', async () => {
    const user = userEvent.setup();
    renderWithProviders(<LoginView />, {
      container: makeContainer({ loginUser: { execute: () => new Promise(() => undefined) } }),
    });
    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'a@b.co');
    await user.type(screen.getByLabelText('Senha'), 'pw');
    await user.click(screen.getByRole('button', { name: 'Entrar' }));
    const busy = await screen.findByRole('button', { name: 'Entrando…' });
    expect(busy.closest('form')).toHaveAttribute('aria-busy', 'true');
    expect(screen.getByRole('status')).toHaveTextContent('Entrando…');
  });
});

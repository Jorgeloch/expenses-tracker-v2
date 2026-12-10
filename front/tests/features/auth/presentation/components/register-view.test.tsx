import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { RegisterView } from '@/features/auth/presentation/components/register-view';
import { ConflictError } from '@/shared/domain/app-error';
import { makeContainer, renderWithProviders } from '../../../../support/render';

describe('RegisterView', () => {
  it('has one h1, labelled fields with the right autocomplete, a hint and a link to login', () => {
    renderWithProviders(<RegisterView />);
    expect(screen.getByRole('heading', { level: 1, name: 'Criar conta' })).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Nome' })).toHaveAttribute('autocomplete', 'name');
    expect(screen.getByRole('textbox', { name: 'E-mail' })).toHaveAttribute(
      'autocomplete',
      'email',
    );
    const password = screen.getByLabelText('Senha');
    expect(password).toHaveAttribute('autocomplete', 'new-password');
    expect(password).toHaveAccessibleDescription('Use pelo menos 8 caracteres.');
    expect(screen.getByRole('link', { name: 'Entrar' })).toHaveAttribute('href', '/login');
  });
  it('shows client validation in a focused summary', async () => {
    const user = userEvent.setup();
    renderWithProviders(<RegisterView />);
    await user.type(screen.getByRole('textbox', { name: 'Nome' }), 'Maria');
    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'not-an-email');
    await user.type(screen.getByLabelText('Senha'), 'short');
    await user.click(screen.getByRole('button', { name: 'Criar conta' }));
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveFocus();
    expect(alert).toHaveTextContent('Informe um e-mail válido.');
    expect(alert).toHaveTextContent('A senha deve ter pelo menos 8 caracteres.');
  });
  it('shows the taken message on the email field', async () => {
    const user = userEvent.setup();
    renderWithProviders(<RegisterView />, {
      container: makeContainer({
        registerUser: { execute: vi.fn().mockRejectedValue(new ConflictError()) },
      }),
    });
    await user.type(screen.getByRole('textbox', { name: 'Nome' }), 'Maria');
    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'maria@example.test');
    await user.type(screen.getByLabelText('Senha'), 'abcdefgh');
    await user.click(screen.getByRole('button', { name: 'Criar conta' }));
    const email = screen.getByRole('textbox', { name: 'E-mail' });
    await vi.waitFor(() => expect(email).toBeInvalid());
    expect(email).toHaveAccessibleDescription(/Este e-mail já está em uso\./);
  });
  it('registers by keyboard only', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<RegisterView />);
    await user.tab();
    await user.keyboard('  Maria ');
    await user.tab();
    await user.keyboard('maria@example.test');
    await user.tab();
    await user.keyboard('abcdefgh{Enter}');
    expect(container.registerUser.execute).toHaveBeenCalledWith({
      name: 'Maria',
      email: 'maria@example.test',
      password: 'abcdefgh',
    });
  });
});

import { zodResolver } from '@hookform/resolvers/zod';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useForm } from 'react-hook-form';
import { describe, expect, it } from 'vitest';
import { PasswordField } from '@/features/auth/presentation/components/password-field';
import { loginSchema, type LoginInput } from '@/features/auth/domain/validation/login.schema';
import { renderWithProviders } from '../../../../support/render';

function Harness({
  autoComplete = 'current-password',
}: {
  autoComplete?: 'current-password' | 'new-password';
}) {
  const form = useForm<LoginInput>({
    resolver: zodResolver(loginSchema),
    mode: 'onTouched',
    defaultValues: { email: '', password: '' },
  });
  return (
    <PasswordField
      control={form.control}
      name="password"
      label="Senha"
      autoComplete={autoComplete}
      description="Use pelo menos 8 caracteres."
    />
  );
}

describe('PasswordField', () => {
  it('is a labelled password input with autocomplete and a hint', () => {
    renderWithProviders(<Harness autoComplete="new-password" />);
    const input = screen.getByLabelText('Senha');
    expect(input).toHaveAttribute('type', 'password');
    expect(input).toHaveAttribute('autocomplete', 'new-password');
    expect(input).toHaveAccessibleDescription('Use pelo menos 8 caracteres.');
  });
  it('has a named toggle with aria-pressed that shows and hides the password', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness />);
    const toggle = screen.getByRole('button', { name: 'Mostrar senha' });
    expect(toggle).toHaveAttribute('aria-pressed', 'false');
    await user.click(toggle);
    expect(toggle).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByLabelText('Senha')).toHaveAttribute('type', 'text');
    await user.click(toggle);
    expect(screen.getByLabelText('Senha')).toHaveAttribute('type', 'password');
  });
  it('shows a translated error as the description', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness />);
    await user.click(screen.getByLabelText('Senha'));
    await user.tab();
    await user.tab();
    expect(screen.getByLabelText('Senha')).toBeInvalid();
    expect(screen.getByLabelText('Senha')).toHaveAccessibleDescription(/Preencha este campo\./);
  });
});

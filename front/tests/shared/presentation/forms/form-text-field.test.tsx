import { zodResolver } from '@hookform/resolvers/zod';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useForm } from 'react-hook-form';
import { describe, expect, it } from 'vitest';
import { loginSchema, type LoginInput } from '@/features/auth/domain/validation/login.schema';
import { FormTextField } from '@/shared/presentation/forms/form-text-field';
import { renderWithProviders } from '../../../support/render';

function Harness() {
  const form = useForm<LoginInput>({
    resolver: zodResolver(loginSchema),
    mode: 'onTouched',
    defaultValues: { email: '', password: '' },
  });
  return (
    <form noValidate onSubmit={form.handleSubmit(() => undefined)}>
      <FormTextField
        control={form.control}
        name="email"
        label="E-mail"
        type="email"
        autoComplete="email"
        description="Usamos para entrar."
      />
      <button type="submit">Enviar</button>
    </form>
  );
}

describe('FormTextField', () => {
  it('has a visible label, the right type and autocomplete', () => {
    renderWithProviders(<Harness />);
    const input = screen.getByRole('textbox', { name: 'E-mail' });
    expect(input).toHaveAttribute('type', 'email');
    expect(input).toHaveAttribute('autocomplete', 'email');
    expect(input).toHaveAccessibleDescription('Usamos para entrar.');
  });
  it('shows the translated error as the accessible description after blur', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness />);
    const input = screen.getByRole('textbox', { name: 'E-mail' });
    await user.click(input);
    await user.tab();
    expect(input).toBeInvalid();
    expect(input).toHaveAccessibleDescription(/Preencha este campo\./);
  });
  it('clears the error once the value is valid', async () => {
    const user = userEvent.setup();
    renderWithProviders(<Harness />);
    const input = screen.getByRole('textbox', { name: 'E-mail' });
    await user.click(input);
    await user.tab();
    await user.type(input, 'a@b.co');
    expect(input).toBeValid();
  });
});

import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { FormErrorSummary } from '@/shared/presentation/forms/form-error-summary';
import { renderWithProviders } from '../../../support/render';

describe('FormErrorSummary', () => {
  it('renders nothing without errors', () => {
    renderWithProviders(<FormErrorSummary title="Corrija" items={[]} />);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
  it('is an alert with a title and links to the fields; links move focus to the field', async () => {
    const user = userEvent.setup();
    renderWithProviders(
      <>
        <FormErrorSummary
          title="Corrija os campos abaixo"
          items={[
            { fieldId: 'field-email', message: 'Informe um e-mail válido.' },
            { fieldId: 'field-password', message: 'Preencha este campo.' },
          ]}
        />
        <label htmlFor="field-email">E-mail</label>
        <input id="field-email" />
        <label htmlFor="field-password">Senha</label>
        <input id="field-password" />
      </>,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('Corrija os campos abaixo');
    await user.click(screen.getByRole('link', { name: 'Informe um e-mail válido.' }));
    expect(screen.getByLabelText('E-mail')).toHaveFocus();
    await user.click(screen.getByRole('link', { name: 'Preencha este campo.' }));
    expect(screen.getByLabelText('Senha')).toHaveFocus();
  });
  it('shows a root message without a title or links', () => {
    renderWithProviders(
      <FormErrorSummary title="Corrija" items={[]} rootMessage="E-mail ou senha incorretos." />,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('E-mail ou senha incorretos.');
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });
  it('can receive focus programmatically', () => {
    const ref = { current: null as HTMLDivElement | null };
    renderWithProviders(<FormErrorSummary title="t" items={[]} rootMessage="x" ref={ref} />);
    ref.current?.focus();
    expect(screen.getByRole('alert')).toHaveFocus();
  });
});

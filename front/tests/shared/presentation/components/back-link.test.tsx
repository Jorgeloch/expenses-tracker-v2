import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { BackLink } from '@/shared/presentation/components/back-link';
import { renderWithProviders } from '../../../support/render';

describe('BackLink', () => {
  it('is a link named "Voltar para Contas" with the given href', () => {
    renderWithProviders(<BackLink href="/accounts?page=2" label="Contas" />);
    expect(screen.getByRole('link', { name: 'Voltar para Contas' })).toHaveAttribute(
      'href',
      '/accounts?page=2',
    );
  });

  it('shows the short name, which is contained in the accessible name', () => {
    renderWithProviders(<BackLink href="/accounts" label="Contas" />);
    const link = screen.getByRole('link');
    expect(link).toHaveTextContent('Contas');
    expect(link.getAttribute('aria-label')).toContain(link.textContent ?? '');
  });

  it('hides its icon from assistive technology', () => {
    renderWithProviders(<BackLink href="/accounts" label="Contas" />);
    const icon = screen.getByRole('link').querySelector('svg')!;
    expect(icon).toHaveAttribute('aria-hidden', 'true');
  });

  it('has a 44px target', () => {
    renderWithProviders(<BackLink href="/accounts" label="Contas" />);
    expect(screen.getByRole('link').className).toContain('min-h-11');
  });
});

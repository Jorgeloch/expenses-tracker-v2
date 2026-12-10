import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { EmptyState } from '@/shared/presentation/components/empty-state';
import { ErrorState } from '@/shared/presentation/components/error-state';
import { LoadingState } from '@/shared/presentation/components/loading-state';
import { PageHeader } from '@/shared/presentation/components/page-header';
import { renderWithProviders } from '../../../support/render';

describe('state components', () => {
  it('LoadingState announces its label', () => {
    renderWithProviders(<LoadingState label="Carregando seus dados…" />);
    expect(screen.getByRole('status', { name: 'Carregando seus dados…' })).toBeInTheDocument();
  });
  it('ErrorState shows the message as an alert and offers a retry', async () => {
    const onRetry = vi.fn();
    renderWithProviders(
      <ErrorState title="Algo deu errado" message="Tente novamente." onRetry={onRetry} />,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('Tente novamente.');
    await userEvent.click(screen.getByRole('button', { name: 'Tentar novamente' }));
    expect(onRetry).toHaveBeenCalled();
  });
  it('EmptyState shows title and description', () => {
    renderWithProviders(<EmptyState title="Nada aqui" description="Ainda não há itens." />);
    expect(screen.getByText('Nada aqui')).toBeInTheDocument();
    expect(screen.getByText('Ainda não há itens.')).toBeInTheDocument();
  });
  it('PageHeader renders the single h1', () => {
    renderWithProviders(<PageHeader title="Início" />);
    expect(screen.getByRole('heading', { level: 1, name: 'Início' })).toBeInTheDocument();
  });
});

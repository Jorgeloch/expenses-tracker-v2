import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { PageHeader } from '@/shared/presentation/components/page-header';
import { renderWithProviders } from '../../../support/render';

describe('PageHeader back link', () => {
  it('renders the back link before the h1 in DOM order', () => {
    renderWithProviders(
      <PageHeader title="Pessoal" back={{ href: '/accounts', label: 'Contas' }} />,
    );
    const link = screen.getByRole('link', { name: 'Voltar para Contas' });
    const heading = screen.getByRole('heading', { level: 1 });
    expect(link.compareDocumentPosition(heading) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('has no link without `back`', () => {
    renderWithProviders(<PageHeader title="Início" />);
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });
});

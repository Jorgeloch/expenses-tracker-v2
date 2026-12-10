import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { HomeView } from '@/features/home/presentation/components/home-view';
import { UnavailableError } from '@/shared/domain/app-error';
import { makeContainer, renderWithProviders } from '../../../../support/render';

describe('HomeView', () => {
  it('greets the user by first name in the single h1 and says the dashboard comes later', async () => {
    renderWithProviders(<HomeView />);
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Olá, Maria!' }),
    ).toBeInTheDocument();
    expect(
      screen.getByText('O painel com a projeção dos seus meses chega em breve.'),
    ).toBeInTheDocument();
  });
  it('shows a loading status first', () => {
    renderWithProviders(<HomeView />, {
      container: makeContainer({ getCurrentUser: { execute: () => new Promise(() => undefined) } }),
    });
    expect(screen.getByRole('status', { name: 'Carregando seus dados…' })).toBeInTheDocument();
  });
  it('shows an error with retry when loading fails', async () => {
    const execute = vi.fn().mockRejectedValueOnce(new UnavailableError()).mockResolvedValue({
      id: 'u1',
      name: 'Maria Silva',
      email: 'm@x.co',
    });
    renderWithProviders(<HomeView />, {
      container: makeContainer({ getCurrentUser: { execute } }),
    });
    expect(await screen.findByRole('alert')).toHaveTextContent(/indisponível/);
    await userEvent.click(screen.getByRole('button', { name: 'Tentar novamente' }));
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Olá, Maria!' }),
    ).toBeInTheDocument();
  });
});

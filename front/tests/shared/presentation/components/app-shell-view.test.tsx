import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { AppShellView } from '@/shared/presentation/components/app-shell-view';
import { renderWithProviders } from '../../../support/render';

function renderShell() {
  return renderWithProviders(
    <AppShellView accountMenu={<button>Conta</button>}>
      <h1>Conteúdo</h1>
    </AppShellView>,
  );
}

describe('AppShellView', () => {
  it('has the landmarks: banner, main and the primary navigation', () => {
    renderShell();
    expect(screen.getByRole('banner')).toBeInTheDocument();
    const main = screen.getByRole('main');
    expect(within(main).getByRole('heading', { level: 1, name: 'Conteúdo' })).toBeInTheDocument();
    expect(screen.getAllByRole('navigation', { name: 'Principal' }).length).toBeGreaterThanOrEqual(
      1,
    );
  });
  it('puts the account menu in the top bar', () => {
    renderShell();
    expect(
      within(screen.getByRole('banner')).getByRole('button', { name: 'Conta' }),
    ).toBeInTheDocument();
  });
  it('has a skip link as the first Tab stop, targeting main', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.tab();
    const skip = screen.getByRole('link', { name: 'Ir para o conteúdo' });
    expect(skip).toHaveFocus();
    expect(skip).toHaveAttribute('href', '#main');
    expect(screen.getByRole('main')).toHaveAttribute('id', 'main');
  });
  it('marks Início as the current page on /', () => {
    renderShell();
    for (const link of screen.getAllByRole('link', { name: 'Início' })) {
      expect(link).toHaveAttribute('aria-current', 'page');
    }
  });
});

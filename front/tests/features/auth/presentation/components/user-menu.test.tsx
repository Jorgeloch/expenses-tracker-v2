import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { UserMenu } from '@/features/auth/presentation/components/user-menu';
import { navigationState } from '../../../../support/navigation';
import { renderWithProviders } from '../../../../support/render';

describe('UserMenu', () => {
  it('has a named account button that opens a dialog with the user, theme and logout', async () => {
    const user = userEvent.setup();
    renderWithProviders(<UserMenu />);
    await user.click(await screen.findByRole('button', { name: 'Menu da conta' }));
    const dialog = await screen.findByRole('dialog');
    expect(dialog).toHaveTextContent('Conectado como Maria Silva');
    expect(screen.getByRole('radiogroup', { name: 'Tema' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Sair' })).toBeInTheDocument();
  });
  it('closes on Escape and gives focus back to the button', async () => {
    const user = userEvent.setup();
    renderWithProviders(<UserMenu />);
    const button = await screen.findByRole('button', { name: 'Menu da conta' });
    await user.click(button);
    await screen.findByRole('dialog');
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    await waitFor(() => expect(button).toHaveFocus());
  });
  it('logs out and goes to /login', async () => {
    const user = userEvent.setup();
    const { container } = renderWithProviders(<UserMenu />);
    await user.click(await screen.findByRole('button', { name: 'Menu da conta' }));
    await user.click(await screen.findByRole('button', { name: 'Sair' }));
    expect(container.logoutUser.execute).toHaveBeenCalled();
    await vi.waitFor(() => expect(navigationState.router.replace).toHaveBeenCalledWith('/login'));
  });
});

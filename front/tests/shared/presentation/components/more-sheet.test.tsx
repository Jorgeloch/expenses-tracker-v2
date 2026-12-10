import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { MoreSheet } from '@/shared/presentation/components/more-sheet';
import { renderWithProviders } from '../../../support/render';

const items = [
  { key: 'a', href: '/a', label: 'Contas', icon: () => null },
  { key: 'b', href: '/b', label: 'Etiquetas', icon: () => null },
];

describe('MoreSheet', () => {
  it('opens a dialog listing the extra destinations', async () => {
    const user = userEvent.setup();
    renderWithProviders(<MoreSheet items={items} pathname="/" />);
    await user.click(screen.getByRole('button', { name: 'Mais' }));
    const dialog = await screen.findByRole('dialog', { name: 'Mais opções' });
    expect(dialog).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Contas' })).toHaveAttribute('href', '/a');
    expect(screen.getByRole('link', { name: 'Etiquetas' })).toHaveAttribute('href', '/b');
  });
  it('moves focus into the sheet and restores it to the trigger on Escape', async () => {
    const user = userEvent.setup();
    renderWithProviders(<MoreSheet items={items} pathname="/" />);
    const trigger = screen.getByRole('button', { name: 'Mais' });
    await user.click(trigger);
    const dialog = await screen.findByRole('dialog');
    expect(dialog.contains(document.activeElement)).toBe(true);
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    await waitFor(() => expect(trigger).toHaveFocus());
  });
  it('marks the current destination', async () => {
    const user = userEvent.setup();
    renderWithProviders(<MoreSheet items={items} pathname="/b" />);
    await user.click(screen.getByRole('button', { name: 'Mais' }));
    expect(await screen.findByRole('link', { name: 'Etiquetas' })).toHaveAttribute(
      'aria-current',
      'page',
    );
  });
});

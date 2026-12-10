import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { ThemeToggle } from '@/shared/presentation/components/theme-toggle';
import { renderWithProviders } from '../../../support/render';

describe('ThemeToggle', () => {
  it('is a radio group with System, Light and Dark, System checked by default', async () => {
    renderWithProviders(<ThemeToggle />);
    expect(await screen.findByRole('radiogroup', { name: 'Tema' })).toBeInTheDocument();
    expect(
      screen
        .getAllByRole('radio')
        .map((r) => r.getAttribute('aria-label') ?? r.closest('label')?.textContent),
    ).toEqual(expect.arrayContaining(['Sistema', 'Claro', 'Escuro']));
    expect(await screen.findByRole('radio', { name: 'Sistema' })).toBeChecked();
  });
  it('applies and persists the choice', async () => {
    const user = userEvent.setup();
    const first = renderWithProviders(<ThemeToggle />);
    await user.click(await screen.findByRole('radio', { name: 'Escuro' }));
    expect(screen.getByRole('radio', { name: 'Escuro' })).toBeChecked();
    expect(window.localStorage.getItem('theme')).toBe('dark');
    expect(document.documentElement).toHaveClass('dark');
    first.unmount();
    renderWithProviders(<ThemeToggle />);
    expect(await screen.findByRole('radio', { name: 'Escuro' })).toBeChecked();
  });
  it('works by keyboard', async () => {
    const user = userEvent.setup();
    renderWithProviders(<ThemeToggle />);
    await screen.findByRole('radio', { name: 'Sistema' });
    await user.tab();
    await user.keyboard('{ArrowRight}');
    expect(screen.getByRole('radio', { name: 'Claro' })).toBeChecked();
  });
  it('has the visible circle inside the clickable label, so clicking it selects the option', async () => {
    renderWithProviders(<ThemeToggle />);
    const radio = await screen.findByRole('radio', { name: 'Escuro' });
    const label = radio.closest('label');
    expect(label).not.toBeNull();
    expect(label!.querySelector('[data-slot="radio-control"]')).not.toBeNull();
  });
});

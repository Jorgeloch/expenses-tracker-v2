import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { BottomNav } from '@/shared/presentation/components/bottom-nav';
import { renderWithProviders } from '../../../support/render';

const make = (n: number) =>
  Array.from({ length: n }, (_, i) => ({
    key: `k${i}`,
    href: i === 0 ? '/' : `/p${i}`,
    label: `Item ${i}`,
    icon: () => null,
  }));

describe('BottomNav', () => {
  it('is a navigation landmark named Principal', () => {
    renderWithProviders(<BottomNav items={make(1)} pathname="/" />);
    expect(screen.getByRole('navigation', { name: 'Principal' })).toBeInTheDocument();
  });
  it('shows up to five items without Mais', () => {
    renderWithProviders(<BottomNav items={make(5)} pathname="/" />);
    const nav = screen.getByRole('navigation', { name: 'Principal' });
    expect(within(nav).getAllByRole('link')).toHaveLength(5);
    expect(within(nav).queryByRole('button', { name: 'Mais' })).not.toBeInTheDocument();
  });
  it('shows four items plus Mais when there are more than five', () => {
    renderWithProviders(<BottomNav items={make(7)} pathname="/" />);
    const nav = screen.getByRole('navigation', { name: 'Principal' });
    expect(within(nav).getAllByRole('link')).toHaveLength(4);
    expect(within(nav).getByRole('button', { name: 'Mais' })).toBeInTheDocument();
  });
  it('marks the current page with aria-current', () => {
    renderWithProviders(<BottomNav items={make(3)} pathname="/p1" />);
    expect(screen.getByRole('link', { name: 'Item 1' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('link', { name: 'Item 0' })).not.toHaveAttribute('aria-current');
  });
  it('keeps the current page marked for nested paths', () => {
    renderWithProviders(<BottomNav items={make(3)} pathname="/p2/detail" />);
    expect(screen.getByRole('link', { name: 'Item 2' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('link', { name: 'Item 0' })).not.toHaveAttribute('aria-current');
  });
});

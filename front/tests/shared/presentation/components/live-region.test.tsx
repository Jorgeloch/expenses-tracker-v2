import { act, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { LiveRegion } from '@/shared/presentation/components/live-region';
import { useLiveRegionStore } from '@/shared/presentation/components/live-region.store';

describe('LiveRegion', () => {
  it('is one polite status region, empty at first', () => {
    render(<LiveRegion />);
    const region = screen.getByRole('status');
    expect(region).toHaveAttribute('aria-live', 'polite');
    expect(region).toBeEmptyDOMElement();
  });
  it('shows announced messages', () => {
    render(<LiveRegion />);
    act(() => useLiveRegionStore.getState().announce('Entrando…'));
    expect(screen.getByRole('status')).toHaveTextContent('Entrando…');
  });
});

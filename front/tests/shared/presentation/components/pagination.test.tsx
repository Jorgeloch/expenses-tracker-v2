import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { useLiveRegionStore } from '@/shared/presentation/components/live-region.store';
import { Pagination } from '@/shared/presentation/components/pagination';
import { renderWithProviders } from '../../../support/render';

describe('Pagination', () => {
  it('shows a labelled nav with the page status and both buttons', () => {
    renderWithProviders(<Pagination page={2} totalPages={5} onPageChange={() => undefined} />);
    const nav = screen.getByRole('navigation', { name: 'Paginação' });
    expect(nav).toHaveTextContent('Página 2 de 5');
    expect(screen.getByRole('button', { name: 'Página anterior' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Próxima página' })).toBeEnabled();
  });

  it('disables previous on the first page and next on the last', () => {
    const { rerender } = renderWithProviders(
      <Pagination page={1} totalPages={3} onPageChange={() => undefined} />,
    );
    expect(screen.getByRole('button', { name: 'Página anterior' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Próxima página' })).toBeEnabled();
    rerender(<Pagination page={3} totalPages={3} onPageChange={() => undefined} />);
    expect(screen.getByRole('button', { name: 'Próxima página' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Página anterior' })).toBeEnabled();
  });

  it('is hidden when there is one page or none', () => {
    const { rerender } = renderWithProviders(
      <Pagination page={1} totalPages={1} onPageChange={() => undefined} />,
    );
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
    rerender(<Pagination page={1} totalPages={0} onPageChange={() => undefined} />);
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('asks for the previous and next pages', async () => {
    const onPageChange = vi.fn();
    const user = userEvent.setup();
    renderWithProviders(<Pagination page={2} totalPages={3} onPageChange={onPageChange} />);
    await user.click(screen.getByRole('button', { name: 'Próxima página' }));
    expect(onPageChange).toHaveBeenLastCalledWith(3);
    await user.click(screen.getByRole('button', { name: 'Página anterior' }));
    expect(onPageChange).toHaveBeenLastCalledWith(1);
  });

  it('has 44px touch targets', () => {
    renderWithProviders(<Pagination page={2} totalPages={3} onPageChange={() => undefined} />);
    for (const name of ['Página anterior', 'Próxima página']) {
      expect(screen.getByRole('button', { name }).className).toContain('min-h-11');
    }
  });

  describe('focus and announcements', () => {
    function Harness({ total = 3, start = 1 }: { total?: number; start?: number }) {
      const [page, setPage] = useState(start);
      return <Pagination page={page} totalPages={total} onPageChange={setPage} />;
    }
    const live = () => useLiveRegionStore.getState().message;

    it('moves focus to the other button when the pressed one becomes disabled', async () => {
      const user = userEvent.setup();
      renderWithProviders(<Harness total={2} />);
      const next = screen.getByRole('button', { name: 'Próxima página' });
      next.focus();
      await user.keyboard('{Enter}');
      expect(screen.getByRole('button', { name: 'Próxima página' })).toBeDisabled();
      await waitFor(() =>
        expect(screen.getByRole('button', { name: 'Página anterior' })).toHaveFocus(),
      );
      await user.keyboard('{Enter}');
      expect(screen.getByRole('button', { name: 'Página anterior' })).toBeDisabled();
      await waitFor(() =>
        expect(screen.getByRole('button', { name: 'Próxima página' })).toHaveFocus(),
      );
    });

    it('keeps focus on the pressed button while it stays enabled', async () => {
      const user = userEvent.setup();
      renderWithProviders(<Harness total={3} />);
      screen.getByRole('button', { name: 'Próxima página' }).focus();
      await user.keyboard('{Enter}');
      expect(screen.getByRole('button', { name: 'Próxima página' })).toHaveFocus();
    });

    it('announces the page on a user page change, not on the first load', async () => {
      useLiveRegionStore.getState().clear();
      const user = userEvent.setup();
      renderWithProviders(<Harness total={3} />);
      expect(live()).toBe('');
      await user.click(screen.getByRole('button', { name: 'Próxima página' }));
      await waitFor(() => expect(live()).toBe('Página 2 de 3'));
    });
  });
});

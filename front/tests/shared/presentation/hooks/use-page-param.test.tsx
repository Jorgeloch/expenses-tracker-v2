import { renderHook } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { usePageParam } from '@/shared/presentation/hooks/use-page-param';
import { navigationState, setSearch } from '../../../support/navigation';

describe('usePageParam', () => {
  it.each([
    ['', 1],
    ['page=abc', 1],
    ['page=0', 1],
    ['page=-1', 1],
    ['page=1.5', 1],
    ['page=1000001', 1],
    ['page=99999999999999999999', 1],
    ['page=3', 3],
  ])('reads %j as page %i', (search, expected) => {
    setSearch(search);
    const { result } = renderHook(() => usePageParam(5));
    expect(result.current.page).toBe(expected);
  });

  it('removes an invalid param from the URL with replace', () => {
    navigationState.pathname = '/accounts';
    setSearch('page=abc');
    renderHook(() => usePageParam(5));
    expect(navigationState.router.replace).toHaveBeenCalledWith('/accounts');
  });

  it('does not replace when the param is missing or valid', () => {
    setSearch('page=2');
    renderHook(() => usePageParam(5));
    setSearch('');
    renderHook(() => usePageParam(5));
    expect(navigationState.router.replace).not.toHaveBeenCalled();
  });

  it('replaces a page above the last one with the last page', () => {
    navigationState.pathname = '/accounts';
    setSearch('page=99');
    const { result } = renderHook(() => usePageParam(2));
    expect(result.current.page).toBe(2);
    expect(navigationState.router.replace).toHaveBeenCalledWith('/accounts?page=2');
  });

  it('waits for the total before correcting an upper bound', () => {
    setSearch('page=99');
    renderHook(() => usePageParam(undefined));
    expect(navigationState.router.replace).not.toHaveBeenCalled();
  });

  it('uses a configurable param and keeps the other params', () => {
    navigationState.pathname = '/accounts/a1';
    setSearch('page=2&cardsPage=3');
    const { result } = renderHook(() => usePageParam(5, 'cardsPage'));
    expect(result.current.page).toBe(3);
    result.current.goToPage(4);
    expect(navigationState.router.push).toHaveBeenCalledWith('/accounts/a1?page=2&cardsPage=4');
    result.current.goToPage(1);
    expect(navigationState.router.push).toHaveBeenLastCalledWith('/accounts/a1?page=2');
  });

  it('goes to a page by pushing the URL, dropping the param for page 1', () => {
    navigationState.pathname = '/accounts';
    setSearch('page=2');
    const { result } = renderHook(() => usePageParam(5));
    result.current.goToPage(3);
    expect(navigationState.router.push).toHaveBeenCalledWith('/accounts?page=3');
    result.current.goToPage(1);
    expect(navigationState.router.push).toHaveBeenLastCalledWith('/accounts');
  });

  it('can replace instead of push (after deleting the last item of a page)', () => {
    navigationState.pathname = '/accounts';
    setSearch('page=2');
    const { result } = renderHook(() => usePageParam(2));
    result.current.goToPage(1, { replace: true });
    expect(navigationState.router.replace).toHaveBeenCalledWith('/accounts');
  });
});

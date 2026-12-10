import { beforeEach, describe, expect, it } from 'vitest';
import { useReturnToStore } from '@/shared/presentation/navigation/return-to.store';

beforeEach(() => useReturnToStore.setState({ hrefs: {} }));

describe('return-to store', () => {
  it('gives the fallback when nothing is remembered', () => {
    expect(useReturnToStore.getState().hrefFor('accounts', '/accounts')).toBe('/accounts');
  });

  it('remembers a list URL with its page', () => {
    useReturnToStore.getState().remember('accounts', '/accounts?page=2');
    expect(useReturnToStore.getState().hrefFor('accounts', '/accounts')).toBe('/accounts?page=2');
  });

  it('ignores an href outside the section and gives the fallback', () => {
    useReturnToStore.getState().remember('accounts', '/other');
    expect(useReturnToStore.getState().hrefFor('accounts', '/accounts')).toBe('/accounts');
    useReturnToStore.getState().remember('accounts', 'https://evil.test/accounts');
    expect(useReturnToStore.getState().hrefFor('accounts', '/accounts')).toBe('/accounts');
  });

  it('keeps sections apart and writes nothing to localStorage', () => {
    useReturnToStore.getState().remember('accounts', '/accounts?page=3');
    expect(useReturnToStore.getState().hrefFor('expenses', '/expenses')).toBe('/expenses');
    expect(window.localStorage.length).toBe(0);
  });
});

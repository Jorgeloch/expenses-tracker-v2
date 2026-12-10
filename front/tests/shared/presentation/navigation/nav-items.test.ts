import { describe, expect, it } from 'vitest';
import { NAV_CONFIG, isCurrent } from '@/shared/presentation/navigation/nav-items';

describe('NAV_CONFIG', () => {
  it('has Início and Contas, in that order', () => {
    expect(NAV_CONFIG.map((item) => [item.key, item.href])).toEqual([
      ['home', '/'],
      ['accounts', '/accounts'],
    ]);
  });

  it('Contas is current on /accounts and below, but not on a look-alike path', () => {
    const accounts = NAV_CONFIG.find((item) => item.key === 'accounts')!;
    expect(isCurrent(accounts, '/accounts')).toBe(true);
    expect(isCurrent(accounts, '/accounts/x')).toBe(true);
    expect(isCurrent(accounts, '/accounts/x/edit')).toBe(true);
    expect(isCurrent(accounts, '/accountsx')).toBe(false);
    expect(isCurrent(accounts, '/')).toBe(false);
  });
});

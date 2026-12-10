import { vi } from 'vitest';
import type { Bank } from '@/features/accounts/domain/entities/bank.entity';
import type { BankAccount } from '@/features/accounts/domain/entities/bank-account.entity';
import type { Card } from '@/features/accounts/domain/entities/card.entity';
import type { BankAccountRepository } from '@/features/accounts/domain/repositories/bank-account.repository';
import type { BankRepository } from '@/features/accounts/domain/repositories/bank.repository';
import type { CardRepository } from '@/features/accounts/domain/repositories/card.repository';
import type { Page } from '@/shared/domain/page';

export const nubank: Bank = { code: 'nubank', name: 'Nubank' };
export const inter: Bank = { code: 'inter', name: 'Inter' };

export const pessoal: BankAccount = {
  id: 'a1',
  bankCode: 'nubank',
  nickname: 'Pessoal',
  closingDay: 1,
  dueDay: 9,
};
export const interAccount: BankAccount = {
  id: 'a2',
  bankCode: 'inter',
  nickname: null,
  closingDay: 8,
  dueDay: 15,
};
export const virtual: Card = {
  id: 'c1',
  bankAccountId: 'a1',
  lastDigits: '9420',
  nickname: 'Virtual',
};

export function pageOf<T>(items: T[], extra: Partial<Page<T>> = {}): Page<T> {
  return {
    items,
    page: 1,
    pageSize: 20,
    totalItems: items.length,
    totalPages: 1,
    ...extra,
  };
}

export function fakeBankRepository(overrides: Partial<BankRepository> = {}): BankRepository {
  return { list: vi.fn(async () => pageOf([nubank, inter])), ...overrides };
}

export function fakeBankAccountRepository(
  overrides: Partial<BankAccountRepository> = {},
): BankAccountRepository {
  return {
    list: vi.fn(async () => pageOf([pessoal, interAccount])),
    get: vi.fn(async () => pessoal),
    create: vi.fn(async () => pessoal),
    update: vi.fn(async () => pessoal),
    delete: vi.fn(async () => undefined),
    ...overrides,
  };
}

export function fakeCardRepository(overrides: Partial<CardRepository> = {}): CardRepository {
  return {
    list: vi.fn(async () => pageOf([virtual])),
    create: vi.fn(async () => virtual),
    update: vi.fn(async () => virtual),
    delete: vi.fn(async () => undefined),
    ...overrides,
  };
}

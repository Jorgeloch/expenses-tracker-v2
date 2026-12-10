import { describe, expect, it } from 'vitest';
import { toBankAccount } from '@/features/accounts/infrastructure/mappers/bank-account.mapper';

describe('toBankAccount', () => {
  it('maps an empty or missing nickname of an account to null', () => {
    const dto = { id: 'a', bankCode: 'nubank', closingDay: 1, dueDay: 9 };
    expect(toBankAccount({ ...dto, nickname: '' }).nickname).toBeNull();
    expect(toBankAccount(dto).nickname).toBeNull();
    expect(toBankAccount({ ...dto, nickname: 'Pessoal' })).toEqual({ ...dto, nickname: 'Pessoal' });
  });
});

import { describe, expect, it } from 'vitest';
import {
  displayName,
  type BankAccount,
} from '@/features/accounts/domain/entities/bank-account.entity';

const account: BankAccount = {
  id: 'a1',
  bankCode: 'nubank',
  nickname: null,
  closingDay: 1,
  dueDay: 9,
};
const banks = [{ code: 'nubank', name: 'Nubank' }];

describe('displayName', () => {
  it('prefers the nickname', () => {
    expect(displayName({ ...account, nickname: 'Pessoal' }, banks)).toBe('Pessoal');
  });
  it('falls back to the bank name', () => {
    expect(displayName(account, banks)).toBe('Nubank');
  });
  it('falls back to the bank code for an unknown bank', () => {
    expect(displayName({ ...account, bankCode: 'xyz' }, banks)).toBe('xyz');
  });
});

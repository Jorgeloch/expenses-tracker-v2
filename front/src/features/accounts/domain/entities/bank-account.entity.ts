import type { Bank } from './bank.entity';

export interface BankAccount {
  readonly id: string;
  readonly bankCode: string;
  readonly nickname: string | null;
  readonly closingDay: number;
  readonly dueDay: number;
}

/** The nickname, else the bank's name, else the bank code. */
export function displayName(account: BankAccount, banks: readonly Bank[]): string {
  if (account.nickname) return account.nickname;
  return banks.find((bank) => bank.code === account.bankCode)?.name ?? account.bankCode;
}

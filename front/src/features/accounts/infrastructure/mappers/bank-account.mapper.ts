import type { BankAccount } from '../../domain/entities/bank-account.entity';
import type { BankAccountResponse } from '../api/bank-account.response';

export function toBankAccount(dto: BankAccountResponse): BankAccount {
  return {
    id: dto.id,
    bankCode: dto.bankCode,
    nickname: dto.nickname ? dto.nickname : null,
    closingDay: dto.closingDay,
    dueDay: dto.dueDay,
  };
}

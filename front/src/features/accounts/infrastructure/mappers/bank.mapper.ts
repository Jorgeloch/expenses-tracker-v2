import type { Bank } from '../../domain/entities/bank.entity';
import type { BankResponse } from '../api/bank.response';

export function toBank(dto: BankResponse): Bank {
  return { code: dto.code, name: dto.name };
}

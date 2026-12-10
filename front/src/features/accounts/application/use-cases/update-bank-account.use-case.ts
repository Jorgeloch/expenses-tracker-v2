import { ValidationError } from '@/shared/domain/app-error';
import type { BankAccount } from '../../domain/entities/bank-account.entity';
import type { BankAccountRepository } from '../../domain/repositories/bank-account.repository';
import {
  updateBankAccountSchema,
  type UpdateBankAccountFormValues,
} from '../../domain/validation/bank-account.schema';

export class UpdateBankAccountUseCase {
  constructor(private readonly repository: BankAccountRepository) {}

  async execute(id: string, input: UpdateBankAccountFormValues): Promise<BankAccount> {
    const parsed = updateBankAccountSchema.safeParse(input);
    if (!parsed.success) throw new ValidationError('invalid bank account input');
    return this.repository.update(id, parsed.data);
  }
}

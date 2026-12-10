import { ValidationError } from '@/shared/domain/app-error';
import type { BankAccount } from '../../domain/entities/bank-account.entity';
import type { BankAccountRepository } from '../../domain/repositories/bank-account.repository';
import {
  createBankAccountSchema,
  type CreateBankAccountFormValues,
} from '../../domain/validation/bank-account.schema';

export class CreateBankAccountUseCase {
  constructor(private readonly repository: BankAccountRepository) {}

  async execute(input: CreateBankAccountFormValues): Promise<BankAccount> {
    const parsed = createBankAccountSchema.safeParse(input);
    if (!parsed.success) throw new ValidationError('invalid bank account input');
    return this.repository.create(parsed.data);
  }
}

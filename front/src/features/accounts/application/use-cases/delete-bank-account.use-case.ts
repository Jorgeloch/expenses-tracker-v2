import { ConflictError } from '@/shared/domain/app-error';
import { AccountInUseError } from '../../domain/errors/account-errors';
import type { BankAccountRepository } from '../../domain/repositories/bank-account.repository';

export class DeleteBankAccountUseCase {
  constructor(private readonly repository: BankAccountRepository) {}

  async execute(id: string): Promise<void> {
    try {
      await this.repository.delete(id);
    } catch (error) {
      if (error instanceof ConflictError) throw new AccountInUseError(error.message);
      throw error;
    }
  }
}

import type { BankAccount } from '../../domain/entities/bank-account.entity';
import type { BankAccountRepository } from '../../domain/repositories/bank-account.repository';

export class GetBankAccountUseCase {
  constructor(private readonly repository: BankAccountRepository) {}

  execute(id: string): Promise<BankAccount> {
    return this.repository.get(id);
  }
}

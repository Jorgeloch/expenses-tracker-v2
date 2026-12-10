import type { Page, PageRequest } from '@/shared/domain/page';
import type { BankAccount } from '../../domain/entities/bank-account.entity';
import type { BankAccountRepository } from '../../domain/repositories/bank-account.repository';

export class ListBankAccountsUseCase {
  constructor(private readonly repository: BankAccountRepository) {}

  execute(request: PageRequest): Promise<Page<BankAccount>> {
    return this.repository.list(request);
  }
}

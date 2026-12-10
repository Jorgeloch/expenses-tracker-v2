import type { Page, PageRequest } from '@/shared/domain/page';
import { mapPage } from '@/shared/infrastructure/http/page-mapper';
import type { BankAccount } from '../../domain/entities/bank-account.entity';
import type { BankAccountRepository } from '../../domain/repositories/bank-account.repository';
import type {
  CreateBankAccountInput,
  UpdateBankAccountInput,
} from '../../domain/validation/bank-account.schema';
import type { BankAccountsApi } from '../api/bank-accounts.api';
import { toBankAccount } from '../mappers/bank-account.mapper';

export class BankAccountRepositoryImpl implements BankAccountRepository {
  constructor(private readonly api: BankAccountsApi) {}

  async list(request: PageRequest): Promise<Page<BankAccount>> {
    return mapPage(await this.api.list(request), toBankAccount);
  }
  async get(id: string): Promise<BankAccount> {
    return toBankAccount(await this.api.get(id));
  }
  async create(input: CreateBankAccountInput): Promise<BankAccount> {
    return toBankAccount(await this.api.create(input));
  }
  async update(id: string, input: UpdateBankAccountInput): Promise<BankAccount> {
    return toBankAccount(await this.api.update(id, input));
  }
  delete(id: string): Promise<void> {
    return this.api.remove(id);
  }
}

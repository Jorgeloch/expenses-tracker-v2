import type { Page, PageRequest } from '@/shared/domain/page';
import type { BankAccount } from '../entities/bank-account.entity';
import type {
  CreateBankAccountInput,
  UpdateBankAccountInput,
} from '../validation/bank-account.schema';

export interface BankAccountRepository {
  list(request: PageRequest): Promise<Page<BankAccount>>;
  get(id: string): Promise<BankAccount>;
  create(input: CreateBankAccountInput): Promise<BankAccount>;
  update(id: string, input: UpdateBankAccountInput): Promise<BankAccount>;
  delete(id: string): Promise<void>;
}

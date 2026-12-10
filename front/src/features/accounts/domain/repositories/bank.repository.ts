import type { Page, PageRequest } from '@/shared/domain/page';
import type { Bank } from '../entities/bank.entity';

export interface BankRepository {
  list(request: PageRequest): Promise<Page<Bank>>;
}

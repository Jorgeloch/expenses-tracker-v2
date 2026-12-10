import { UnexpectedResponseError } from '@/shared/domain/app-error';
import type { Bank } from '../../domain/entities/bank.entity';
import type { BankRepository } from '../../domain/repositories/bank.repository';

const PAGE_SIZE = 100;

/** The banks are a small fixed list: one page. More than that is noticed, not hidden. */
export class ListBanksUseCase {
  constructor(private readonly repository: BankRepository) {}

  async execute(): Promise<Bank[]> {
    const page = await this.repository.list({ pageSize: PAGE_SIZE });
    if (page.totalPages > 1) throw new UnexpectedResponseError('more banks than one page');
    return page.items;
  }
}

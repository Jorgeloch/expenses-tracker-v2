import type { Page, PageRequest } from '@/shared/domain/page';
import { mapPage } from '@/shared/infrastructure/http/page-mapper';
import type { Bank } from '../../domain/entities/bank.entity';
import type { BankRepository } from '../../domain/repositories/bank.repository';
import type { BanksApi } from '../api/banks.api';
import { toBank } from '../mappers/bank.mapper';

export class BankRepositoryImpl implements BankRepository {
  constructor(private readonly api: BanksApi) {}

  async list(request: PageRequest): Promise<Page<Bank>> {
    return mapPage(await this.api.list(request), toBank);
  }
}

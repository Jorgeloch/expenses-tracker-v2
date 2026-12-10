import { toPageQuery, type PageRequest } from '@/shared/domain/page';
import { pageSchema, type PageDto } from '@/shared/infrastructure/api/page.schema';
import type { HttpClient } from '@/shared/infrastructure/http/http-client';
import { bankResponseSchema, type BankResponse } from './bank.response';

export class BanksApi {
  constructor(private readonly http: HttpClient) {}

  list(request: PageRequest): Promise<PageDto<BankResponse>> {
    return this.http.get('/core/banks', pageSchema(bankResponseSchema), {
      query: toPageQuery(request),
    });
  }
}

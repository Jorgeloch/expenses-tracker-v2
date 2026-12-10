import { z } from 'zod';
import { toPageQuery, type PageRequest } from '@/shared/domain/page';
import { pageSchema, type PageDto } from '@/shared/infrastructure/api/page.schema';
import type { HttpClient } from '@/shared/infrastructure/http/http-client';
import type {
  CreateBankAccountInput,
  UpdateBankAccountInput,
} from '../../domain/validation/bank-account.schema';
import { bankAccountResponseSchema, type BankAccountResponse } from './bank-account.response';

const path = (id: string) => `/core/bank-accounts/${encodeURIComponent(id)}`;

export class BankAccountsApi {
  constructor(private readonly http: HttpClient) {}

  list(request: PageRequest): Promise<PageDto<BankAccountResponse>> {
    return this.http.get('/core/bank-accounts', pageSchema(bankAccountResponseSchema), {
      query: toPageQuery(request),
    });
  }

  get(id: string): Promise<BankAccountResponse> {
    return this.http.get(path(id), bankAccountResponseSchema);
  }

  create(input: CreateBankAccountInput): Promise<BankAccountResponse> {
    const { nickname, ...rest } = input;
    const body = nickname === '' ? rest : { ...rest, nickname };
    return this.http.post('/core/bank-accounts', bankAccountResponseSchema, body);
  }

  /** Every editable field is sent; an empty nickname clears it. */
  update(id: string, input: UpdateBankAccountInput): Promise<BankAccountResponse> {
    return this.http.patch(path(id), bankAccountResponseSchema, input);
  }

  async remove(id: string): Promise<void> {
    await this.http.delete(path(id), z.void());
  }
}

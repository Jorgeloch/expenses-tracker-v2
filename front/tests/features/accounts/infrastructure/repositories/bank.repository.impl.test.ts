import { describe, expect, it } from 'vitest';
import { BanksApi } from '@/features/accounts/infrastructure/api/banks.api';
import { BankRepositoryImpl } from '@/features/accounts/infrastructure/repositories/bank.repository.impl';
import { envelope, fakeHttp, json, pageOf } from '../../../../support/http';

describe('BankRepositoryImpl', () => {
  it('maps a page of banks', async () => {
    const { http } = fakeHttp(() =>
      json(200, envelope(pageOf([{ code: 'nubank', name: 'Nubank' }], { totalItems: 1 }))),
    );
    const page = await new BankRepositoryImpl(new BanksApi(http)).list({});
    expect(page).toEqual({
      items: [{ code: 'nubank', name: 'Nubank' }],
      page: 1,
      pageSize: 20,
      totalItems: 1,
      totalPages: 1,
    });
  });
});

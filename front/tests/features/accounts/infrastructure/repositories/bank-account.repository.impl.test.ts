import { describe, expect, it } from 'vitest';
import { BankAccountsApi } from '@/features/accounts/infrastructure/api/bank-accounts.api';
import { BankAccountRepositoryImpl } from '@/features/accounts/infrastructure/repositories/bank-account.repository.impl';
import { envelope, fakeHttp, json, pageOf } from '../../../../support/http';

describe('BankAccountRepositoryImpl', () => {
  it('maps a page of accounts and creates, updates and deletes', async () => {
    const dto = { id: 'a1', bankCode: 'nubank', nickname: '', closingDay: 1, dueDay: 9 };
    const mapped = { id: 'a1', bankCode: 'nubank', nickname: null, closingDay: 1, dueDay: 9 };
    const { http } = fakeHttp(() => json(200, envelope(pageOf([dto]))));
    const repository = new BankAccountRepositoryImpl(new BankAccountsApi(http));
    expect((await repository.list({})).items).toEqual([mapped]);

    const single = fakeHttp(() => json(200, envelope(dto)));
    const one = new BankAccountRepositoryImpl(new BankAccountsApi(single.http));
    expect(await one.get('a1')).toEqual(mapped);
    expect(
      await one.create({ bankCode: 'nubank', nickname: '', closingDay: 1, dueDay: 9 }),
    ).toEqual(mapped);
    expect(await one.update('a1', { nickname: '', closingDay: 1, dueDay: 9 })).toEqual(mapped);

    const del = fakeHttp(() => new Response(null, { status: 204 }));
    await new BankAccountRepositoryImpl(new BankAccountsApi(del.http)).delete('a1');
    expect(del.lastCall().method).toBe('DELETE');
  });
});

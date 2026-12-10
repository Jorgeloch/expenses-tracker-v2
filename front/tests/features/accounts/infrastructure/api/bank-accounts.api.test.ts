import { describe, expect, it } from 'vitest';
import { BankAccountsApi } from '@/features/accounts/infrastructure/api/bank-accounts.api';
import { envelope, fakeHttp, json, pageOf } from '../../../../support/http';

const account = { id: 'a1', bankCode: 'nubank', nickname: 'Pessoal', closingDay: 1, dueDay: 9 };

describe('BankAccountsApi', () => {
  it('lists with the page in the query (page 1 is the default and is dropped)', async () => {
    const { http, lastCall } = fakeHttp(() => json(200, envelope(pageOf([account]))));
    const api = new BankAccountsApi(http);
    await api.list({ page: 1 });
    expect(lastCall().url).toBe('/bff/core/bank-accounts');
    await api.list({ page: 2 });
    expect(lastCall().url).toBe('/bff/core/bank-accounts?page=2');
  });

  it('gets one account by id, encoding the id', async () => {
    const { http, lastCall } = fakeHttp(() => json(200, envelope(account)));
    await new BankAccountsApi(http).get('a/1');
    expect(lastCall().url).toBe('/bff/core/bank-accounts/a%2F1');
  });

  it('creates, sending the nickname only when given', async () => {
    const { http, lastCall } = fakeHttp(() => json(201, envelope(account)));
    const api = new BankAccountsApi(http);
    await api.create({ bankCode: 'nubank', nickname: '', closingDay: 1, dueDay: 9 });
    expect(lastCall()).toMatchObject({
      url: '/bff/core/bank-accounts',
      method: 'POST',
      body: { bankCode: 'nubank', closingDay: 1, dueDay: 9 },
    });
    expect(lastCall().body).not.toHaveProperty('nickname');
    await api.create({ bankCode: 'nubank', nickname: 'Pessoal', closingDay: 1, dueDay: 9 });
    expect(lastCall().body).toEqual({
      bankCode: 'nubank',
      nickname: 'Pessoal',
      closingDay: 1,
      dueDay: 9,
    });
  });

  it('patches every editable field, an empty nickname clearing it', async () => {
    const { http, lastCall } = fakeHttp(() => json(200, envelope(account)));
    await new BankAccountsApi(http).update('a1', { nickname: '', closingDay: 3, dueDay: 10 });
    expect(lastCall()).toMatchObject({
      url: '/bff/core/bank-accounts/a1',
      method: 'PATCH',
      body: { nickname: '', closingDay: 3, dueDay: 10 },
    });
  });

  it('deletes with a 204', async () => {
    const { http, lastCall } = fakeHttp(() => new Response(null, { status: 204 }));
    await expect(new BankAccountsApi(http).remove('a1')).resolves.toBeUndefined();
    expect(lastCall()).toMatchObject({ url: '/bff/core/bank-accounts/a1', method: 'DELETE' });
  });

  it('maps 404 and 409 to their errors', async () => {
    const notFound = fakeHttp(() => json(404, envelope({ code: 'not_found' }, 'error')));
    await expect(new BankAccountsApi(notFound.http).get('x')).rejects.toMatchObject({
      kind: 'not_found',
    });
    const conflict = fakeHttp(() => json(409, envelope({ code: 'conflict' }, 'error')));
    await expect(new BankAccountsApi(conflict.http).remove('a1')).rejects.toMatchObject({
      kind: 'conflict',
    });
  });

  it('rejects a malformed account', async () => {
    const { http } = fakeHttp(() => json(200, envelope({ id: 'a1' })));
    await expect(new BankAccountsApi(http).get('a1')).rejects.toMatchObject({ kind: 'unexpected' });
  });
});

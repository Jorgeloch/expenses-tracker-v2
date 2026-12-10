import { describe, expect, it } from 'vitest';
import { CardsApi } from '@/features/accounts/infrastructure/api/cards.api';
import { envelope, fakeHttp, json, pageOf } from '../../../../support/http';

const card = { id: 'c1', bankAccountId: 'a1', lastDigits: '9420', nickname: 'Virtual' };

describe('CardsApi', () => {
  it('lists the cards of an account', async () => {
    const { http, lastCall } = fakeHttp(() => json(200, envelope(pageOf([card]))));
    await new CardsApi(http).list('a1', { page: 2 });
    expect(lastCall().url).toBe('/bff/core/bank-accounts/a1/cards?page=2');
  });

  it('creates a card, sending the nickname only when given', async () => {
    const { http, lastCall } = fakeHttp(() => json(201, envelope(card)));
    const api = new CardsApi(http);
    await api.create('a1', { lastDigits: '9420', nickname: '' });
    expect(lastCall()).toMatchObject({
      url: '/bff/core/bank-accounts/a1/cards',
      method: 'POST',
      body: { lastDigits: '9420' },
    });
    expect(lastCall().body).not.toHaveProperty('nickname');
    await api.create('a1', { lastDigits: '9420', nickname: 'Virtual' });
    expect(lastCall().body).toEqual({ lastDigits: '9420', nickname: 'Virtual' });
  });

  it('patches every editable field', async () => {
    const { http, lastCall } = fakeHttp(() => json(200, envelope(card)));
    await new CardsApi(http).update('c1', { lastDigits: '1111', nickname: '' });
    expect(lastCall()).toMatchObject({
      url: '/bff/core/cards/c1',
      method: 'PATCH',
      body: { lastDigits: '1111', nickname: '' },
    });
  });

  it('deletes a card', async () => {
    const { http, lastCall } = fakeHttp(() => new Response(null, { status: 204 }));
    await new CardsApi(http).remove('c1');
    expect(lastCall()).toMatchObject({ url: '/bff/core/cards/c1', method: 'DELETE' });
  });

  it('maps a 409 to ConflictError and a malformed card to UnexpectedResponseError', async () => {
    const conflict = fakeHttp(() => json(409, envelope({ code: 'conflict' }, 'error')));
    await expect(
      new CardsApi(conflict.http).create('a1', { lastDigits: '9420', nickname: '' }),
    ).rejects.toMatchObject({ kind: 'conflict' });
    const bad = fakeHttp(() => json(200, envelope({ id: 'c1' })));
    await expect(
      new CardsApi(bad.http).update('c1', { lastDigits: '1', nickname: '' }),
    ).rejects.toMatchObject({ kind: 'unexpected' });
  });
});

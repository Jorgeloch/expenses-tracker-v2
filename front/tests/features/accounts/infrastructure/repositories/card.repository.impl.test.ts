import { describe, expect, it } from 'vitest';
import { CardsApi } from '@/features/accounts/infrastructure/api/cards.api';
import { CardRepositoryImpl } from '@/features/accounts/infrastructure/repositories/card.repository.impl';
import { envelope, fakeHttp, json, pageOf } from '../../../../support/http';

describe('CardRepositoryImpl', () => {
  it('maps a page of cards and creates, updates and deletes', async () => {
    const dto = { id: 'c1', bankAccountId: 'a1', lastDigits: '9420', nickname: 'Virtual' };
    const list = fakeHttp(() => json(200, envelope(pageOf([dto]))));
    const repository = new CardRepositoryImpl(new CardsApi(list.http));
    expect((await repository.list('a1', {})).items).toEqual([dto]);

    const single = fakeHttp(() => json(200, envelope(dto)));
    const one = new CardRepositoryImpl(new CardsApi(single.http));
    expect(await one.create('a1', { lastDigits: '9420', nickname: 'Virtual' })).toEqual(dto);
    expect(await one.update('c1', { lastDigits: '9420', nickname: 'Virtual' })).toEqual(dto);

    const del = fakeHttp(() => new Response(null, { status: 204 }));
    await new CardRepositoryImpl(new CardsApi(del.http)).delete('c1');
    expect(del.lastCall().url).toBe('/bff/core/cards/c1');
  });
});

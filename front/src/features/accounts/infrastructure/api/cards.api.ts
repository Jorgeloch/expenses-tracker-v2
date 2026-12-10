import { z } from 'zod';
import { toPageQuery, type PageRequest } from '@/shared/domain/page';
import { pageSchema, type PageDto } from '@/shared/infrastructure/api/page.schema';
import type { HttpClient } from '@/shared/infrastructure/http/http-client';
import type { CardInput } from '../../domain/validation/card.schema';
import { cardResponseSchema, type CardResponse } from './card.response';

const cardsOf = (accountId: string) => `/core/bank-accounts/${encodeURIComponent(accountId)}/cards`;
const cardPath = (id: string) => `/core/cards/${encodeURIComponent(id)}`;

export class CardsApi {
  constructor(private readonly http: HttpClient) {}

  list(accountId: string, request: PageRequest): Promise<PageDto<CardResponse>> {
    return this.http.get(cardsOf(accountId), pageSchema(cardResponseSchema), {
      query: toPageQuery(request),
    });
  }

  create(accountId: string, input: CardInput): Promise<CardResponse> {
    const { nickname, ...rest } = input;
    const body = nickname === '' ? rest : { ...rest, nickname };
    return this.http.post(cardsOf(accountId), cardResponseSchema, body);
  }

  update(id: string, input: CardInput): Promise<CardResponse> {
    return this.http.patch(cardPath(id), cardResponseSchema, input);
  }

  async remove(id: string): Promise<void> {
    await this.http.delete(cardPath(id), z.void());
  }
}

import type { Page, PageRequest } from '@/shared/domain/page';
import { mapPage } from '@/shared/infrastructure/http/page-mapper';
import type { Card } from '../../domain/entities/card.entity';
import type { CardRepository } from '../../domain/repositories/card.repository';
import type { CardInput } from '../../domain/validation/card.schema';
import type { CardsApi } from '../api/cards.api';
import { toCard } from '../mappers/card.mapper';

export class CardRepositoryImpl implements CardRepository {
  constructor(private readonly api: CardsApi) {}

  async list(bankAccountId: string, request: PageRequest): Promise<Page<Card>> {
    return mapPage(await this.api.list(bankAccountId, request), toCard);
  }
  async create(bankAccountId: string, input: CardInput): Promise<Card> {
    return toCard(await this.api.create(bankAccountId, input));
  }
  async update(id: string, input: CardInput): Promise<Card> {
    return toCard(await this.api.update(id, input));
  }
  delete(id: string): Promise<void> {
    return this.api.remove(id);
  }
}

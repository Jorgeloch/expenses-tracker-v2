import type { Page, PageRequest } from '@/shared/domain/page';
import type { Card } from '../../domain/entities/card.entity';
import type { CardRepository } from '../../domain/repositories/card.repository';

export class ListCardsUseCase {
  constructor(private readonly repository: CardRepository) {}

  execute(bankAccountId: string, request: PageRequest): Promise<Page<Card>> {
    return this.repository.list(bankAccountId, request);
  }
}

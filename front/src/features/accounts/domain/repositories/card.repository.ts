import type { Page, PageRequest } from '@/shared/domain/page';
import type { Card } from '../entities/card.entity';
import type { CardInput } from '../validation/card.schema';

export interface CardRepository {
  list(bankAccountId: string, request: PageRequest): Promise<Page<Card>>;
  create(bankAccountId: string, input: CardInput): Promise<Card>;
  update(id: string, input: CardInput): Promise<Card>;
  delete(id: string): Promise<void>;
}

import { ConflictError, ValidationError } from '@/shared/domain/app-error';
import type { Card } from '../../domain/entities/card.entity';
import { DuplicateCardDigitsError } from '../../domain/errors/account-errors';
import type { CardRepository } from '../../domain/repositories/card.repository';
import { cardSchema, type CardFormValues } from '../../domain/validation/card.schema';

export class CreateCardUseCase {
  constructor(private readonly repository: CardRepository) {}

  async execute(bankAccountId: string, input: CardFormValues): Promise<Card> {
    const parsed = cardSchema.safeParse(input);
    if (!parsed.success) throw new ValidationError('invalid card input');
    try {
      return await this.repository.create(bankAccountId, parsed.data);
    } catch (error) {
      if (error instanceof ConflictError) throw new DuplicateCardDigitsError(error.message);
      throw error;
    }
  }
}

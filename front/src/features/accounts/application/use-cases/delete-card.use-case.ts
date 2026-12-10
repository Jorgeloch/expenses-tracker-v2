import type { CardRepository } from '../../domain/repositories/card.repository';

export class DeleteCardUseCase {
  constructor(private readonly repository: CardRepository) {}

  execute(id: string): Promise<void> {
    return this.repository.delete(id);
  }
}

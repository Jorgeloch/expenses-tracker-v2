import type { Card } from '../../domain/entities/card.entity';
import type { CardResponse } from '../api/card.response';

export function toCard(dto: CardResponse): Card {
  return {
    id: dto.id,
    bankAccountId: dto.bankAccountId,
    lastDigits: dto.lastDigits,
    nickname: dto.nickname ? dto.nickname : null,
  };
}

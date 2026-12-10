import { describe, expect, it } from 'vitest';
import { toCard } from '@/features/accounts/infrastructure/mappers/card.mapper';

describe('toCard', () => {
  it('maps an empty or missing nickname of a card to null', () => {
    const dto = { id: 'c', bankAccountId: 'a', lastDigits: '9420' };
    expect(toCard({ ...dto, nickname: '' }).nickname).toBeNull();
    expect(toCard(dto).nickname).toBeNull();
    expect(toCard({ ...dto, nickname: 'Virtual' }).nickname).toBe('Virtual');
  });
});

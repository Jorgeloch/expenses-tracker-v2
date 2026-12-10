import { describe, expect, it } from 'vitest';
import { cardResponseSchema } from '@/features/accounts/infrastructure/api/card.response';

describe('cardResponseSchema', () => {
  it('accepts the required fields and ignores extras', () => {
    expect(
      cardResponseSchema.safeParse({ id: 'c', bankAccountId: 'a', lastDigits: '9420', x: 1 })
        .success,
    ).toBe(true);
  });

  it.each([[{ id: 'c', lastDigits: '9420' }], [{ id: 'c', bankAccountId: 'a', lastDigits: 9420 }]])(
    'rejects a malformed payload %#',
    (value) => {
      expect(cardResponseSchema.safeParse(value).success).toBe(false);
    },
  );
});

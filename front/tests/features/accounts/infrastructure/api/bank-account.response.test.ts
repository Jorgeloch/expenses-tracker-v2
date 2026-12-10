import { describe, expect, it } from 'vitest';
import { bankAccountResponseSchema } from '@/features/accounts/infrastructure/api/bank-account.response';

describe('bankAccountResponseSchema', () => {
  it('accepts the required fields and ignores extras', () => {
    expect(
      bankAccountResponseSchema.safeParse({
        id: 'a',
        bankCode: 'nubank',
        closingDay: 1,
        dueDay: 9,
        extra: true,
      }).success,
    ).toBe(true);
  });

  it.each([
    [{ id: 'a', bankCode: 'n', closingDay: 1 }],
    [{ id: 'a', bankCode: 'n', closingDay: '1', dueDay: 9 }],
  ])('rejects a malformed payload %#', (value) => {
    expect(bankAccountResponseSchema.safeParse(value).success).toBe(false);
  });
});

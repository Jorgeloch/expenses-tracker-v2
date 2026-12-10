import { describe, expect, it } from 'vitest';
import { bankResponseSchema } from '@/features/accounts/infrastructure/api/bank.response';

describe('bankResponseSchema', () => {
  it('accepts the required fields and ignores extras', () => {
    expect(bankResponseSchema.safeParse({ code: 'nubank', name: 'Nubank', x: 1 }).success).toBe(
      true,
    );
  });

  it('rejects a malformed payload', () => {
    expect(bankResponseSchema.safeParse({ code: 'nubank' }).success).toBe(false);
  });
});

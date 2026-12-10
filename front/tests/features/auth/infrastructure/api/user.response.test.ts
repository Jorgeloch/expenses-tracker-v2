import { describe, expect, it } from 'vitest';
import { userResponseSchema } from '@/features/auth/infrastructure/api/user.response';

describe('userResponseSchema', () => {
  it('accepts a full user and ignores extra fields', () => {
    expect(
      userResponseSchema.safeParse({ id: 'u', name: 'M', email: 'm@x.co', extra: 1 }).success,
    ).toBe(true);
  });
  it.each([
    [{ name: 'M', email: 'm@x.co' }],
    [{ id: 'u', name: 'M' }],
    [{ id: 'u', email: 'm@x.co' }],
    [{ id: 1, name: 'M', email: 'm@x.co' }],
  ])('rejects %j', (value) => {
    expect(userResponseSchema.safeParse(value).success).toBe(false);
  });
});

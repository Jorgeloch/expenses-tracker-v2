import { describe, expect, it } from 'vitest';
import { toUser } from '@/features/auth/infrastructure/mappers/user.mapper';

describe('toUser', () => {
  it('maps a DTO to the entity', () => {
    expect(toUser({ id: 'u1', name: 'Maria Silva', email: 'm@x.co' })).toEqual({
      id: 'u1',
      name: 'Maria Silva',
      email: 'm@x.co',
    });
  });
});

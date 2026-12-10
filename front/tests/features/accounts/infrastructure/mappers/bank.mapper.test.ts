import { describe, expect, it } from 'vitest';
import { toBank } from '@/features/accounts/infrastructure/mappers/bank.mapper';

describe('toBank', () => {
  it('maps a bank', () => {
    expect(toBank({ code: 'nubank', name: 'Nubank' })).toEqual({ code: 'nubank', name: 'Nubank' });
  });
});

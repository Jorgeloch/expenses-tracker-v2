import { describe, expect, it } from 'vitest';
import { toPageQuery } from '@/shared/domain/page';

describe('toPageQuery', () => {
  it('drops defaults and undefined', () => {
    expect(toPageQuery({})).toEqual({});
    expect(toPageQuery({ page: 1, pageSize: 20 })).toEqual({});
  });
  it('keeps non defaults', () => {
    expect(toPageQuery({ page: 3 })).toEqual({ page: 3 });
    expect(toPageQuery({ page: 2, pageSize: 50 })).toEqual({ page: 2, pageSize: 50 });
  });
});

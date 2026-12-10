import { describe, expect, it } from 'vitest';
import { z } from 'zod';
import { pageSchema } from '@/shared/infrastructure/api/page.schema';

const schema = pageSchema(z.object({ id: z.string() }));
const valid = { items: [{ id: 'a' }], page: 1, pageSize: 20, totalItems: 1, totalPages: 1 };

describe('pageSchema', () => {
  it('accepts a page, including an empty one', () => {
    expect(schema.safeParse(valid).success).toBe(true);
    expect(schema.safeParse({ ...valid, items: [], totalItems: 0, totalPages: 0 }).success).toBe(
      true,
    );
  });
  it.each([
    ['missing items', { ...valid, items: undefined }],
    ['bad item', { ...valid, items: [{ id: 1 }] }],
    ['missing totalPages', { ...valid, totalPages: undefined }],
    ['string page', { ...valid, page: '1' }],
    ['fractional size', { ...valid, pageSize: 1.5 }],
  ])('rejects %s', (_label, value) => {
    expect(schema.safeParse(value).success).toBe(false);
  });
});

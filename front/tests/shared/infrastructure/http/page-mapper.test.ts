import { describe, expect, it } from 'vitest';
import { mapPage } from '@/shared/infrastructure/http/page-mapper';

describe('mapPage', () => {
  it('maps the items and keeps the paging fields', () => {
    expect(
      mapPage(
        { items: [1, 2], page: 2, pageSize: 2, totalItems: 5, totalPages: 3 },
        (n) => `n${n}`,
      ),
    ).toEqual({ items: ['n1', 'n2'], page: 2, pageSize: 2, totalItems: 5, totalPages: 3 });
  });
});

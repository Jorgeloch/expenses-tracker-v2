import type { Page } from '@/shared/domain/page';
import type { PageDto } from '../api/page.schema';

export function mapPage<D, T>(dto: PageDto<D>, mapItem: (item: D) => T): Page<T> {
  return {
    items: dto.items.map(mapItem),
    page: dto.page,
    pageSize: dto.pageSize,
    totalItems: dto.totalItems,
    totalPages: dto.totalPages,
  };
}

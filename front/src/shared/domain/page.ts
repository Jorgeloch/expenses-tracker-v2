export interface Page<T> {
  items: T[];
  page: number;
  pageSize: number;
  totalItems: number;
  totalPages: number;
}

export interface PageRequest {
  page?: number;
  pageSize?: number;
}

export const DEFAULT_PAGE = 1;
export const DEFAULT_PAGE_SIZE = 20;

/** Query parameters of a page request; defaults are dropped. */
export function toPageQuery(request: PageRequest): Record<string, number> {
  const query: Record<string, number> = {};
  if (request.page !== undefined && request.page !== DEFAULT_PAGE) query.page = request.page;
  if (request.pageSize !== undefined && request.pageSize !== DEFAULT_PAGE_SIZE) {
    query.pageSize = request.pageSize;
  }
  return query;
}

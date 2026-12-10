import { describe, expect, it } from 'vitest';
import { BanksApi } from '@/features/accounts/infrastructure/api/banks.api';
import { envelope, fakeHttp, json, pageOf } from '../../../../support/http';

describe('BanksApi', () => {
  it('lists banks through the proxy, sending only non-default paging', async () => {
    const { http, lastCall } = fakeHttp(() =>
      json(200, envelope(pageOf([{ code: 'nubank', name: 'Nubank' }]))),
    );
    const page = await new BanksApi(http).list({ pageSize: 100 });
    expect(lastCall().url).toBe('/bff/core/banks?pageSize=100');
    expect(lastCall().method).toBe('GET');
    expect(page.items).toEqual([{ code: 'nubank', name: 'Nubank' }]);
  });

  it('rejects a malformed page with UnexpectedResponseError', async () => {
    const { http } = fakeHttp(() => json(200, envelope({ items: [{ code: 1 }] })));
    await expect(new BanksApi(http).list({})).rejects.toMatchObject({ kind: 'unexpected' });
  });
});

import { describe, expect, it, vi } from 'vitest';
import { ListBanksUseCase } from '@/features/accounts/application/use-cases/list-banks.use-case';
import { UnexpectedResponseError } from '@/shared/domain/app-error';
import { fakeBankRepository, inter, nubank, pageOf } from '../../../../support/accounts-fakes';

describe('ListBanksUseCase', () => {
  it('asks for one page of 100 and returns the banks', async () => {
    const repository = fakeBankRepository();
    expect(await new ListBanksUseCase(repository).execute()).toEqual([nubank, inter]);
    expect(repository.list).toHaveBeenCalledWith({ pageSize: 100 });
  });

  it('fails loudly when there are more banks than one page', async () => {
    const repository = fakeBankRepository({
      list: vi.fn(async () => pageOf([nubank], { totalPages: 2 })),
    });
    await expect(new ListBanksUseCase(repository).execute()).rejects.toBeInstanceOf(
      UnexpectedResponseError,
    );
  });
});

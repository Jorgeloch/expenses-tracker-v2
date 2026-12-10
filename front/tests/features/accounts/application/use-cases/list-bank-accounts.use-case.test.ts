import { describe, expect, it, vi } from 'vitest';
import { ListBankAccountsUseCase } from '@/features/accounts/application/use-cases/list-bank-accounts.use-case';
import {
  fakeBankAccountRepository,
  interAccount,
  pessoal,
  pageOf,
} from '../../../../support/accounts-fakes';

describe('ListBankAccountsUseCase', () => {
  it('delegates the page request', async () => {
    const repository = fakeBankAccountRepository({
      list: vi.fn(async () => pageOf([pessoal, interAccount], { page: 2, totalPages: 2 })),
    });
    const page = await new ListBankAccountsUseCase(repository).execute({ page: 2 });
    expect(repository.list).toHaveBeenCalledWith({ page: 2 });
    expect(page.items).toHaveLength(2);
  });
});

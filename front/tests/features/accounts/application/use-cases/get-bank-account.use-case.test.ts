import { describe, expect, it, vi } from 'vitest';
import { GetBankAccountUseCase } from '@/features/accounts/application/use-cases/get-bank-account.use-case';
import { NotFoundError } from '@/shared/domain/app-error';
import { fakeBankAccountRepository, pessoal } from '../../../../support/accounts-fakes';

describe('GetBankAccountUseCase', () => {
  it('delegates and propagates a not found', async () => {
    const repository = fakeBankAccountRepository();
    expect(await new GetBankAccountUseCase(repository).execute('a1')).toEqual(pessoal);
    expect(repository.get).toHaveBeenCalledWith('a1');
    const missing = fakeBankAccountRepository({
      get: vi.fn().mockRejectedValue(new NotFoundError()),
    });
    await expect(new GetBankAccountUseCase(missing).execute('x')).rejects.toBeInstanceOf(
      NotFoundError,
    );
  });
});

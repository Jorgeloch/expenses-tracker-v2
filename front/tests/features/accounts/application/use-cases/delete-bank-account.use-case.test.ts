import { describe, expect, it, vi } from 'vitest';
import { DeleteBankAccountUseCase } from '@/features/accounts/application/use-cases/delete-bank-account.use-case';
import { AccountInUseError } from '@/features/accounts/domain/errors/account-errors';
import { ConflictError, NotFoundError } from '@/shared/domain/app-error';
import { fakeBankAccountRepository } from '../../../../support/accounts-fakes';

describe('DeleteBankAccountUseCase', () => {
  it('deletes', async () => {
    const repository = fakeBankAccountRepository();
    await new DeleteBankAccountUseCase(repository).execute('a1');
    expect(repository.delete).toHaveBeenCalledWith('a1');
  });

  it('turns a conflict into AccountInUseError, and keeps other errors', async () => {
    const conflict = fakeBankAccountRepository({
      delete: vi.fn().mockRejectedValue(new ConflictError()),
    });
    await expect(new DeleteBankAccountUseCase(conflict).execute('a1')).rejects.toBeInstanceOf(
      AccountInUseError,
    );
    const missing = fakeBankAccountRepository({
      delete: vi.fn().mockRejectedValue(new NotFoundError()),
    });
    await expect(new DeleteBankAccountUseCase(missing).execute('a1')).rejects.toBeInstanceOf(
      NotFoundError,
    );
  });
});

import { describe, expect, it } from 'vitest';
import { UpdateBankAccountUseCase } from '@/features/accounts/application/use-cases/update-bank-account.use-case';
import { ValidationError } from '@/shared/domain/app-error';
import { fakeBankAccountRepository } from '../../../../support/accounts-fakes';

describe('UpdateBankAccountUseCase', () => {
  it('rejects invalid input without calling the repository', async () => {
    const repository = fakeBankAccountRepository();
    await expect(
      new UpdateBankAccountUseCase(repository).execute('a1', {
        nickname: '',
        closingDay: '',
        dueDay: '9',
      }),
    ).rejects.toBeInstanceOf(ValidationError);
    expect(repository.update).not.toHaveBeenCalled();
  });

  it('updates with every field, accepting an already parsed input', async () => {
    const repository = fakeBankAccountRepository();
    await new UpdateBankAccountUseCase(repository).execute('a1', {
      nickname: '',
      closingDay: 3,
      dueDay: 10,
    });
    expect(repository.update).toHaveBeenCalledWith('a1', {
      nickname: '',
      closingDay: 3,
      dueDay: 10,
    });
  });
});

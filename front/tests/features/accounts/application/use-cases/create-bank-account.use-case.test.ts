import { describe, expect, it } from 'vitest';
import { CreateBankAccountUseCase } from '@/features/accounts/application/use-cases/create-bank-account.use-case';
import { ValidationError } from '@/shared/domain/app-error';
import { fakeBankAccountRepository, pessoal } from '../../../../support/accounts-fakes';

const valid = { bankCode: 'nubank', nickname: ' Pessoal ', closingDay: '1', dueDay: '9' };

describe('CreateBankAccountUseCase', () => {
  it('rejects invalid input without calling the repository', async () => {
    const repository = fakeBankAccountRepository();
    await expect(
      new CreateBankAccountUseCase(repository).execute({ ...valid, closingDay: '40' }),
    ).rejects.toBeInstanceOf(ValidationError);
    expect(repository.create).not.toHaveBeenCalled();
  });

  it('creates with the parsed values', async () => {
    const repository = fakeBankAccountRepository();
    expect(await new CreateBankAccountUseCase(repository).execute(valid)).toEqual(pessoal);
    expect(repository.create).toHaveBeenCalledWith({
      bankCode: 'nubank',
      nickname: 'Pessoal',
      closingDay: 1,
      dueDay: 9,
    });
  });
});

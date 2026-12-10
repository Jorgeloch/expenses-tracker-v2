import { describe, expect, it, vi } from 'vitest';
import { CreateCardUseCase } from '@/features/accounts/application/use-cases/create-card.use-case';
import { DuplicateCardDigitsError } from '@/features/accounts/domain/errors/account-errors';
import { ConflictError, ValidationError } from '@/shared/domain/app-error';
import { fakeCardRepository } from '../../../../support/accounts-fakes';

describe('CreateCardUseCase', () => {
  it('rejects invalid digits without calling the repository', async () => {
    const repository = fakeCardRepository();
    await expect(
      new CreateCardUseCase(repository).execute('a1', { lastDigits: '12', nickname: '' }),
    ).rejects.toBeInstanceOf(ValidationError);
    expect(repository.create).not.toHaveBeenCalled();
  });

  it('creates with the trimmed values', async () => {
    const repository = fakeCardRepository();
    await new CreateCardUseCase(repository).execute('a1', {
      lastDigits: ' 9420 ',
      nickname: ' V ',
    });
    expect(repository.create).toHaveBeenCalledWith('a1', { lastDigits: '9420', nickname: 'V' });
  });

  it('turns a conflict into DuplicateCardDigitsError', async () => {
    const repository = fakeCardRepository({
      create: vi.fn().mockRejectedValue(new ConflictError()),
    });
    await expect(
      new CreateCardUseCase(repository).execute('a1', { lastDigits: '9420', nickname: '' }),
    ).rejects.toBeInstanceOf(DuplicateCardDigitsError);
  });
});

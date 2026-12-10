import { describe, expect, it, vi } from 'vitest';
import { UpdateCardUseCase } from '@/features/accounts/application/use-cases/update-card.use-case';
import { DuplicateCardDigitsError } from '@/features/accounts/domain/errors/account-errors';
import { ConflictError, ValidationError } from '@/shared/domain/app-error';
import { fakeCardRepository } from '../../../../support/accounts-fakes';

describe('UpdateCardUseCase', () => {
  it('rejects invalid input, updates, and maps a conflict', async () => {
    const repository = fakeCardRepository();
    await expect(
      new UpdateCardUseCase(repository).execute('c1', { lastDigits: 'abcd', nickname: '' }),
    ).rejects.toBeInstanceOf(ValidationError);
    expect(repository.update).not.toHaveBeenCalled();
    await new UpdateCardUseCase(repository).execute('c1', { lastDigits: '1111', nickname: '' });
    expect(repository.update).toHaveBeenCalledWith('c1', { lastDigits: '1111', nickname: '' });

    const conflict = fakeCardRepository({ update: vi.fn().mockRejectedValue(new ConflictError()) });
    await expect(
      new UpdateCardUseCase(conflict).execute('c1', { lastDigits: '1111', nickname: '' }),
    ).rejects.toBeInstanceOf(DuplicateCardDigitsError);
  });
});

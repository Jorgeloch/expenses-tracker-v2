import { describe, expect, it, vi } from 'vitest';
import { DeleteCardUseCase } from '@/features/accounts/application/use-cases/delete-card.use-case';
import { NotFoundError } from '@/shared/domain/app-error';
import { fakeCardRepository } from '../../../../support/accounts-fakes';

describe('DeleteCardUseCase', () => {
  it('deletes and propagates errors', async () => {
    const repository = fakeCardRepository();
    await new DeleteCardUseCase(repository).execute('c1');
    expect(repository.delete).toHaveBeenCalledWith('c1');
    const missing = fakeCardRepository({ delete: vi.fn().mockRejectedValue(new NotFoundError()) });
    await expect(new DeleteCardUseCase(missing).execute('c1')).rejects.toBeInstanceOf(
      NotFoundError,
    );
  });
});

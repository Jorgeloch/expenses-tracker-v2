import { describe, expect, it } from 'vitest';
import { ListCardsUseCase } from '@/features/accounts/application/use-cases/list-cards.use-case';
import { fakeCardRepository, virtual } from '../../../../support/accounts-fakes';

describe('ListCardsUseCase', () => {
  it('delegates the account and the page request', async () => {
    const repository = fakeCardRepository();
    const page = await new ListCardsUseCase(repository).execute('a1', { page: 2 });
    expect(repository.list).toHaveBeenCalledWith('a1', { page: 2 });
    expect(page.items).toEqual([virtual]);
  });
});

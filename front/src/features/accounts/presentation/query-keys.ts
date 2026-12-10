/** React Query keys of the accounts feature (ADR 0035: mutations invalidate by these). */
export const queryKeys = {
  banks: ['banks'] as const,
  /** Every page of the account list. */
  bankAccounts: ['bank-accounts'] as const,
  bankAccountsPage: (page: number) => ['bank-accounts', { page }] as const,
  bankAccount: (id: string) => ['bank-account', id] as const,
  /** Every page of the cards of one account. */
  cardsOf: (accountId: string) => ['cards', accountId] as const,
  cardsPage: (accountId: string, page: number) => ['cards', accountId, { page }] as const,
};

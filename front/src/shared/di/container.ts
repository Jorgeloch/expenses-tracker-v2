import { CreateBankAccountUseCase } from '@/features/accounts/application/use-cases/create-bank-account.use-case';
import { CreateCardUseCase } from '@/features/accounts/application/use-cases/create-card.use-case';
import { DeleteBankAccountUseCase } from '@/features/accounts/application/use-cases/delete-bank-account.use-case';
import { DeleteCardUseCase } from '@/features/accounts/application/use-cases/delete-card.use-case';
import { GetBankAccountUseCase } from '@/features/accounts/application/use-cases/get-bank-account.use-case';
import { ListBankAccountsUseCase } from '@/features/accounts/application/use-cases/list-bank-accounts.use-case';
import { ListBanksUseCase } from '@/features/accounts/application/use-cases/list-banks.use-case';
import { ListCardsUseCase } from '@/features/accounts/application/use-cases/list-cards.use-case';
import { UpdateBankAccountUseCase } from '@/features/accounts/application/use-cases/update-bank-account.use-case';
import { UpdateCardUseCase } from '@/features/accounts/application/use-cases/update-card.use-case';
import { BankAccountsApi } from '@/features/accounts/infrastructure/api/bank-accounts.api';
import { BanksApi } from '@/features/accounts/infrastructure/api/banks.api';
import { CardsApi } from '@/features/accounts/infrastructure/api/cards.api';
import { BankAccountRepositoryImpl } from '@/features/accounts/infrastructure/repositories/bank-account.repository.impl';
import { BankRepositoryImpl } from '@/features/accounts/infrastructure/repositories/bank.repository.impl';
import { CardRepositoryImpl } from '@/features/accounts/infrastructure/repositories/card.repository.impl';
import { GetCurrentUserUseCase } from '@/features/auth/application/use-cases/get-current-user.use-case';
import { LoginUserUseCase } from '@/features/auth/application/use-cases/login-user.use-case';
import { LogoutUserUseCase } from '@/features/auth/application/use-cases/logout-user.use-case';
import { RegisterUserUseCase } from '@/features/auth/application/use-cases/register-user.use-case';
import { AuthApi } from '@/features/auth/infrastructure/api/auth.api';
import { AuthRepositoryImpl } from '@/features/auth/infrastructure/repositories/auth.repository.impl';
import { FetchHttpClient } from '@/shared/infrastructure/http/http-client';

type Executable<T extends { execute: (...args: never[]) => unknown }> = Pick<T, 'execute'>;

/** What ViewModels see: only the `execute` of each use case, so tests can fake them. */
export interface Container {
  loginUser: Executable<LoginUserUseCase>;
  registerUser: Executable<RegisterUserUseCase>;
  logoutUser: Executable<LogoutUserUseCase>;
  getCurrentUser: Executable<GetCurrentUserUseCase>;
  listBanks: Executable<ListBanksUseCase>;
  listBankAccounts: Executable<ListBankAccountsUseCase>;
  getBankAccount: Executable<GetBankAccountUseCase>;
  createBankAccount: Executable<CreateBankAccountUseCase>;
  updateBankAccount: Executable<UpdateBankAccountUseCase>;
  deleteBankAccount: Executable<DeleteBankAccountUseCase>;
  listCards: Executable<ListCardsUseCase>;
  createCard: Executable<CreateCardUseCase>;
  updateCard: Executable<UpdateCardUseCase>;
  deleteCard: Executable<DeleteCardUseCase>;
}

/** Composition root: wires infrastructure into use cases. The BFF base path is `/bff`. */
export function createContainer(): Container {
  const http = new FetchHttpClient('/bff');
  const auth = new AuthRepositoryImpl(new AuthApi(http));
  const banks = new BankRepositoryImpl(new BanksApi(http));
  const accounts = new BankAccountRepositoryImpl(new BankAccountsApi(http));
  const cards = new CardRepositoryImpl(new CardsApi(http));
  return {
    loginUser: new LoginUserUseCase(auth),
    registerUser: new RegisterUserUseCase(auth),
    logoutUser: new LogoutUserUseCase(auth),
    getCurrentUser: new GetCurrentUserUseCase(auth),
    listBanks: new ListBanksUseCase(banks),
    listBankAccounts: new ListBankAccountsUseCase(accounts),
    getBankAccount: new GetBankAccountUseCase(accounts),
    createBankAccount: new CreateBankAccountUseCase(accounts),
    updateBankAccount: new UpdateBankAccountUseCase(accounts),
    deleteBankAccount: new DeleteBankAccountUseCase(accounts),
    listCards: new ListCardsUseCase(cards),
    createCard: new CreateCardUseCase(cards),
    updateCard: new UpdateCardUseCase(cards),
    deleteCard: new DeleteCardUseCase(cards),
  };
}
